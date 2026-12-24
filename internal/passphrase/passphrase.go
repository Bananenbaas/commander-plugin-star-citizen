// Package passphrase finds the passphrase of the game's telemetry on this PC:
// in the plugin's own passphrase.txt and in the game's player profiles.
package passphrase

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf16"
)

const (
	maxFile    = 4 << 10 // bytes read of passphrase.txt
	maxProfile = 1 << 20 // bytes read of a player profile
	maxLength  = 128     // characters in a passphrase
)

const hidden = "(hidden)"

// Secret holds a passphrase that no print, log or JSON shows; only Reveal
// gives it. Compare secrets through Reveal: == compares the pointers.
type Secret struct {
	// A pointer, because fmt does not call the methods below on a Secret in
	// an unexported field. It then prints an address and not the text.
	v *string
}

func NewSecret(v string) Secret { return Secret{&v} }

// Reveal gives the passphrase itself, "" for the zero value.
func (s Secret) Reveal() string {
	if s.v == nil {
		return ""
	}
	return *s.v
}

func (Secret) String() string               { return hidden }
func (Secret) GoString() string             { return hidden }
func (Secret) Format(f fmt.State, _ rune)   { io.WriteString(f, hidden) }
func (Secret) MarshalText() ([]byte, error) { return []byte(hidden), nil }

// Source says where a passphrase comes from, in words for the log. It is not
// a path, since that can hold a user name.
type Source string

const (
	SourceFile    Source = "passphrase.txt"
	SourceProfile Source = "game profile"
)

// Candidate is a passphrase that the game may accept.
type Candidate struct {
	Secret Secret
	Source Source
}

// Game says whether the game runs, and from where.
type Game struct {
	Running bool
	Exe     string // full path of StarCitizen.exe, "" when unknown
}

// Options says where Find looks.
type Options struct {
	PluginDir string   // the plugin's folder, with data\passphrase.txt
	Game      Game     // from RunningGame
	Roots     []string // channel folders for when Game.Exe is unknown, such as DefaultRoots
}

// DefaultRoots are the channel folders of a default install of the game.
var DefaultRoots = []string{
	`C:\Program Files\Roberts Space Industries\StarCitizen\LIVE`,
	`C:\Program Files\Roberts Space Industries\StarCitizen\PTU`,
	`C:\Program Files\Roberts Space Industries\StarCitizen\EPTU`,
}

// Why Find found nothing.
var (
	ErrNoGame       = errors.New("no passphrase found, and the game does not run")
	ErrNoPassphrase = errors.New("no passphrase found in the running game's profiles")
	ErrNoGameFolder = errors.New("no passphrase found, and the running game's folder is unknown")
)

// Find lists the passphrases to try, in this order and each value once: the
// one in passphrase.txt, then those of the game's player profiles, last
// changed first. What cannot be read or used is left out. An empty list comes
// with one of the three errors above; there are no others.
func Find(o Options) ([]Candidate, error) {
	var found []Candidate
	add := func(p string, source Source) {
		if !slices.ContainsFunc(found, func(c Candidate) bool { return c.Secret.Reveal() == p }) {
			found = append(found, Candidate{NewSecret(p), source})
		}
	}

	if data, err := readStart(filepath.Join(o.PluginDir, "data", "passphrase.txt"), maxFile); err == nil {
		if p := strings.TrimSpace(decode(data)); Valid(p) {
			add(p, SourceFile)
		}
	}
	roots := o.Roots
	if o.Game.Exe != "" {
		roots = []string{filepath.Dir(filepath.Dir(o.Game.Exe))} // <channel>\Bin64\StarCitizen.exe
	}
	for _, path := range profiles(roots) {
		// Read in one go, so that the game's file is open only for a moment.
		data, err := readStart(path, maxProfile)
		if err != nil {
			continue
		}
		if p, ok := FromProfileXML(bytes.NewReader(data)); ok {
			add(p, SourceProfile)
		}
	}

	switch {
	case len(found) > 0:
		return found, nil
	case !o.Game.Running:
		return nil, ErrNoGame
	case o.Game.Exe == "":
		return nil, ErrNoGameFolder
	default:
		return nil, ErrNoPassphrase
	}
}

// Valid reports whether p can be a passphrase: 1 to 128 printable ASCII
// characters without a space at either end.
func Valid(p string) bool {
	if p == "" || len(p) > maxLength || p[0] == ' ' || p[len(p)-1] == ' ' {
		return false
	}
	for i := range len(p) {
		if p[i] < 0x20 || p[i] > 0x7E {
			return false
		}
	}
	return true
}

// FromProfileXML gives the first valid passphrase in a player profile (an
// attributes.xml), without the white space around it. It reads 1 MiB at most
// and stops at the first thing that is not XML.
func FromProfileXML(r io.Reader) (string, bool) {
	d := xml.NewDecoder(io.LimitReader(r, maxProfile))
	for {
		token, err := d.Token()
		if err != nil {
			return "", false
		}
		element, ok := token.(xml.StartElement)
		if !ok || element.Name.Local != "Attr" {
			continue
		}
		var name, value string
		for _, a := range element.Attr {
			switch a.Name.Local {
			case "name":
				name = a.Value
			case "value":
				value = strings.TrimSpace(a.Value)
			}
		}
		if name == "GameTelemetryPassphrase" && Valid(value) {
			return value, true
		}
	}
}

// profiles lists the player profiles in the channel folders, last changed
// first.
func profiles(roots []string) []string {
	paths := roots
	for _, name := range []string{"USER", "Client", "*", "Profiles", "*", "attributes.xml"} {
		paths = children(paths, name)
	}
	type profile struct {
		path    string
		changed time.Time
	}
	var list []profile
	for _, path := range paths {
		if info, err := os.Stat(path); err == nil {
			list = append(list, profile{path, info.ModTime()})
		}
	}
	slices.SortStableFunc(list, func(a, b profile) int { return b.changed.Compare(a.changed) })
	sorted := make([]string, len(list))
	for i, p := range list {
		sorted[i] = p.path
	}
	return sorted
}

// children lists what is called name in the folders, in any letter case; "*"
// stands for everything. A folder that cannot be read has no children.
func children(folders []string, name string) []string {
	var paths []string
	for _, folder := range folders {
		entries, _ := os.ReadDir(folder)
		for _, e := range entries {
			if name == "*" || strings.EqualFold(e.Name(), name) {
				paths = append(paths, filepath.Join(folder, e.Name()))
			}
		}
	}
	return paths
}

// readStart reads at most the first limit bytes of a file.
func readStart(path string, limit int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, limit))
}

// decode reads text as UTF-8, or as UTF-16 when it starts with that mark:
// Windows PowerShell's > writes UTF-16.
func decode(data []byte) string {
	var order binary.ByteOrder
	switch {
	case bytes.HasPrefix(data, []byte{0xFF, 0xFE}):
		order = binary.LittleEndian
	case bytes.HasPrefix(data, []byte{0xFE, 0xFF}):
		order = binary.BigEndian
	default:
		return string(bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF}))
	}
	var units []uint16
	for rest := data[2:]; len(rest) >= 2; rest = rest[2:] {
		units = append(units, order.Uint16(rest))
	}
	return string(utf16.Decode(units))
}
