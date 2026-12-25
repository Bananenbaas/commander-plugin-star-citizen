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
	maxFileBytes        = 4 << 10
	maxProfileBytes     = 1 << 20
	maxProfiles         = 16
	maxPassphraseLength = 128

	staysClosedFor = 500 * time.Millisecond
	readAgainUntil = 2 * time.Second
)

const hidden = "(hidden)"

type notComparable [0]func()

type Secret struct {
	_ notComparable
	v *string
}

func NewSecret(v string) Secret { return Secret{v: &v} }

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

type Source string

const (
	SourceFile    Source = "passphrase.txt"
	SourceProfile Source = "the game's settings files"
)

type Candidate struct {
	Secret Secret
	Source Source
}

type Game struct {
	Running bool
	Exe     string
}

type Options struct {
	PluginDir        string
	Game             Game
	FallbackChannels []string
}

func (o Options) channelFolders() []string {
	switch {
	case !o.Game.Running:
		return nil
	case o.Game.Exe == "":
		return o.FallbackChannels
	}
	return []string{channelOf(o.Game.Exe)}
}

func channelOf(exe string) string {
	binaries := filepath.Dir(exe)
	return filepath.Dir(binaries)
}

var DefaultChannels = []string{
	`C:\Program Files\Roberts Space Industries\StarCitizen\LIVE`,
	`C:\Program Files\Roberts Space Industries\StarCitizen\PTU`,
	`C:\Program Files\Roberts Space Industries\StarCitizen\EPTU`,
}

var (
	ErrNoGame       = errors.New("no passphrase found, and the game does not run")
	ErrNoPassphrase = errors.New("no passphrase found in the running game's profiles")
	ErrNoGameFolder = errors.New("no passphrase found, and the running game's folder is unknown, or it or a profile in it cannot be read")
)

type Finder struct {
	readByPath map[string]reading
	open       func(path string) (*os.File, error)
}

type profile struct {
	path            string
	changedUnixNano int64
	size            int64
}

type reading struct {
	profile profile
	secret  Secret
	settled bool
}

func (f *Finder) Forget() { f.readByPath = nil }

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
	list, clientFolderReadable := profiles(o.channelFolders())
	secrets, allRead := f.readProfiles(list)
	for _, secret := range secrets {
		add(secret.Reveal(), SourceProfile)
	}

	switch {
	case len(found) > 0:
		return found, nil
	case !o.Game.Running:
		return nil, ErrNoGame
	case o.Game.Exe == "" || !clientFolderReadable || !allRead:
		return nil, ErrNoGameFolder
	default:
		return nil, ErrNoPassphrase
	}
}

func (f *Finder) FileIgnored(pluginDir string) bool {
	p, err := f.readFile(pluginDir)
	return err != nil || p != "" && !Valid(p)
}

func (f *Finder) readFile(pluginDir string) (string, error) {
	data, err := f.readStart(filepath.Join(pluginDir, "data", "passphrase.txt"), maxFileBytes)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	return strings.TrimSpace(decode(data)), err
}

func (f *Finder) readProfiles(list []profile) (found []Secret, allRead bool) {
	allRead = true
	remembered := make(map[string]reading)
	for _, p := range list {
		last, known := f.readByPath[p.path]
		age := time.Since(time.Unix(0, p.changedUnixNano))
		inFuture := age < 0
		mayStillBeSaved := !inFuture && age < staysClosedFor
		if (!last.settled || last.profile != p) && !mayStillBeSaved {
			data, err := f.readStart(p.path, maxProfileBytes)
			if err == nil {
				text, _ := FromProfileXML(bytes.NewReader(data))
				last, known = reading{p, NewSecret(text), inFuture || age >= readAgainUntil}, true
			} else {
				allRead = false
			}
		}
		if known {
			remembered[p.path] = last
		}
		if last.secret.Reveal() != "" {
			found = append(found, last.secret)
		}
	}
	f.readByPath = remembered
	return found, allRead
}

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

func Valid(p string) bool {
	if p == "" || len(p) > maxPassphraseLength || p[0] == ' ' || p[len(p)-1] == ' ' {
		return false
	}
	for i := range len(p) {
		if p[i] < 0x20 || p[i] > 0x7E {
			return false
		}
	}
	return true
}

func FromProfileXML(r io.Reader) (string, bool) {
	d := xml.NewDecoder(io.LimitReader(r, maxProfileBytes))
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

func profiles(channels []string) (list []profile, clientFolderReadable bool) {
	paths, _ := children(channels, "USER")
	paths, _ = children(paths, "Client")
	paths, clientFolderReadable = children(paths, "*")
	for _, name := range []string{"Profiles", "*", "attributes.xml"} {
		paths, _ = children(paths, name)
	}
	for _, path := range paths {
		if info, err := os.Stat(path); err == nil {
			list = append(list, profile{path, info.ModTime().UnixNano(), info.Size()})
		}
	}
	slices.SortStableFunc(list, func(a, b profile) int { return cmp.Compare(b.changedUnixNano, a.changedUnixNano) })
	return list[:min(len(list), maxProfiles)], clientFolderReadable
}

func children(folders []string, name string) (paths []string, readable bool) {
	for _, folder := range folders {
		entries, err := os.ReadDir(folder)
		readable = readable || err == nil
		for _, e := range entries {
			folderOrLink := !e.Type().IsRegular()
			if strings.EqualFold(e.Name(), name) || name == "*" && folderOrLink {
				paths = append(paths, filepath.Join(folder, e.Name()))
			}
		}
	}
	return paths, readable
}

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
