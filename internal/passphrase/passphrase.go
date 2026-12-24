// Package passphrase finds the passphrase of the game's telemetry on this PC:
// in the plugin's own passphrase.txt and in the game's player profiles.
package passphrase

import (
	"bytes"
	"cmp"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf16"
)

const (
	maxFile     = 4 << 10 // bytes read of passphrase.txt
	maxProfile  = 1 << 20 // bytes read of a player profile
	maxProfiles = 16      // player profiles looked at
	maxLength   = 128     // characters in a passphrase

	freshTime  = 500 * time.Millisecond // a profile that changed less long ago stays closed
	settleTime = 2 * time.Second        // and is not remembered until this long after a change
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
	// Exe is the full path of StarCitizen.exe, "" when unknown. Never log it:
	// it can hold a Windows user name.
	Exe string
}

// Options says where Find looks.
type Options struct {
	PluginDir string   // the plugin's folder, with data\passphrase.txt
	Game      Game     // from RunningGame
	Roots     []string // channel folders for when the game runs and Game.Exe is unknown, such as DefaultRoots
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
	ErrNoGameFolder = errors.New("no passphrase found, and the running game's folder is unknown or cannot be read")
)

// Finder finds passphrases. It remembers what it read in a player profile, so
// that it opens the game's file again only after a change. The zero value is
// ready to use, by one goroutine at a time.
type Finder struct {
	read map[string]reading                  // by path, from the last round
	open func(path string) (*os.File, error) // openShared when nil; for tests
}

// profile is a player profile as it was at one moment.
type profile struct {
	path    string
	changed int64 // Unix time in nanoseconds
	size    int64
}

// reading is what a profile held; an empty Secret is a profile without a
// passphrase.
type reading struct {
	profile profile
	secret  Secret
}

// Find lists the passphrases to try, in this order and each value once: the
// one in passphrase.txt, then, only while the game runs, those of its player
// profiles, last changed first. What cannot be read or used is left out. An
// empty list comes with one of the three errors above; there are no others.
func (f *Finder) Find(o Options) ([]Candidate, error) {
	var found []Candidate
	add := func(p string, source Source) {
		if !slices.ContainsFunc(found, func(c Candidate) bool { return c.Secret.Reveal() == p }) {
			found = append(found, Candidate{NewSecret(p), source})
		}
	}

	if p, err := f.readFile(o.PluginDir); err == nil && Valid(p) {
		add(p, SourceFile)
	}
	var roots []string
	switch {
	case !o.Game.Running: // the game's files are left alone
	case o.Game.Exe != "":
		roots = []string{filepath.Dir(filepath.Dir(o.Game.Exe))} // <channel>\Bin64\StarCitizen.exe
	default:
		roots = o.Roots
	}
	list, readable := profiles(roots)
	for _, secret := range f.readProfiles(list) {
		add(secret.Reveal(), SourceProfile)
	}

	switch {
	case len(found) > 0:
		return found, nil
	case !o.Game.Running:
		return nil, ErrNoGame
	case o.Game.Exe == "" || !readable:
		return nil, ErrNoGameFolder
	default:
		return nil, ErrNoPassphrase
	}
}

// FileIgnored reports whether passphrase.txt is there but of no use: it
// cannot be read, or its text cannot be a passphrase. A blank file is fine.
func (f *Finder) FileIgnored(pluginDir string) bool {
	p, err := f.readFile(pluginDir)
	return err != nil || p != "" && !Valid(p)
}

// readFile gives the text of passphrase.txt without the white space around
// it, "" when there is no such file.
func (f *Finder) readFile(pluginDir string) (string, error) {
	data, err := f.readStart(filepath.Join(pluginDir, "data", "passphrase.txt"), maxFile)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	return strings.TrimSpace(decode(data)), err
}

// readProfiles gives the passphrases in the profiles and opens only those
// that are new or changed. Profiles that are not in the list are forgotten.
func (f *Finder) readProfiles(list []profile) []Secret {
	var found []Secret
	read := make(map[string]reading)
	for _, p := range list {
		last, known := f.read[p.path]
		if !known || last.profile != p {
			age := time.Since(time.Unix(0, p.changed))
			// The game may still be saving a fresh file, so what it held before
			// counts for now. A time in the future, from a wrong clock, is not
			// fresh: it would keep the file closed for good.
			if fresh := age >= 0 && age < freshTime; !fresh {
				data, err := f.readStart(p.path, maxProfile)
				if err != nil {
					continue
				}
				text, _ := FromProfileXML(bytes.NewReader(data))
				last, known = reading{p, NewSecret(text)}, age >= settleTime
			}
		}
		if known {
			read[p.path] = last
		}
		if last.secret.Reveal() != "" {
			found = append(found, last.secret)
		}
	}
	f.read = read
	return found
}

// readStart reads at most the first limit bytes of a file, in one go, so that
// it is open only for a moment.
func (f *Finder) readStart(path string, limit int64) ([]byte, error) {
	open := f.open
	if open == nil {
		open = openShared
	}
	file, err := open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return io.ReadAll(io.LimitReader(file, limit))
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
// first and not more than maxProfiles. It also reports whether any of the
// folders has a USER\Client that can be read.
func profiles(roots []string) (list []profile, readable bool) {
	paths, _ := children(roots, "USER")
	paths, _ = children(paths, "Client")
	paths, readable = children(paths, "*")
	for _, name := range []string{"Profiles", "*", "attributes.xml"} {
		paths, _ = children(paths, name)
	}
	for _, path := range paths {
		if info, err := os.Stat(path); err == nil {
			list = append(list, profile{path, info.ModTime().UnixNano(), info.Size()})
		}
	}
	slices.SortStableFunc(list, func(a, b profile) int { return cmp.Compare(b.changed, a.changed) })
	return list[:min(len(list), maxProfiles)], readable
}

// children lists what is called name in the folders, in any letter case; "*"
// stands for every folder. It also reports whether any of the folders could be
// read.
func children(folders []string, name string) (paths []string, readable bool) {
	for _, folder := range folders {
		entries, err := os.ReadDir(folder)
		readable = readable || err == nil
		for _, e := range entries {
			// A link counts as a folder, since it can lead to one.
			if strings.EqualFold(e.Name(), name) || name == "*" && !e.Type().IsRegular() {
				paths = append(paths, filepath.Join(folder, e.Name()))
			}
		}
	}
	return paths, readable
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
