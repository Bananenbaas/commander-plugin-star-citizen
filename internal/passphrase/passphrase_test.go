package passphrase

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"

	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf16"
)

// All passphrases in these tests are made up.
const (
	fromFile    = "canal-iris-diamond"
	fromProfile = "pilot-comet-harbour"
)

func write(t *testing.T, path, content string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func writeFile(t *testing.T, pluginDir, content string) {
	t.Helper()
	write(t, filepath.Join(pluginDir, "data", "passphrase.txt"), content)
}

// writeProfile uses the lower-case folder names of a real install.
func writeProfile(t *testing.T, channel, client, profile, content string) string {
	t.Helper()
	return write(t, filepath.Join(channel, "user", "client", client, "Profiles", profile, "attributes.xml"), content)
}

func profileXML(value string) string {
	return `<Attributes Version="35"><Attr name="GameTelemetryPassphrase" value="` + value + `"/></Attributes>`
}

func setChanged(t *testing.T, path string, ago time.Duration) {
	t.Helper()
	when := time.Now().Add(-ago)
	if err := os.Chtimes(path, when, when); err != nil {
		t.Fatal(err)
	}
}

// expect checks the candidates, written as "value (source)", in order.
func expect(t *testing.T, o Options, want ...string) {
	t.Helper()
	found, err := Find(o)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	var got []string
	for _, c := range found {
		got = append(got, fmt.Sprintf("%s (%s)", c.Secret.Reveal(), c.Source))
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestFileThenProfile(t *testing.T) {
	plugin, channel := t.TempDir(), t.TempDir()
	writeFile(t, plugin, fromFile)
	writeProfile(t, channel, "0", "default", profileXML(fromProfile))
	expect(t, Options{PluginDir: plugin, Roots: []string{channel}},
		fromFile+" (passphrase.txt)", fromProfile+" (game profile)")
}

func TestBlankFileIsSkipped(t *testing.T) {
	tests := map[string]string{
		"empty":             "",
		"white space":       " \r\n\t\r\n",
		"only a mark":       "\xEF\xBB\xBF",
		"too long":          strings.Repeat("a", 129),
		"two lines":         "canal\r\niris",
		"other letters":     "pilot-é",
		"UTF-16, no mark":   "c\x00a\x00n\x00a\x00l\x00",
		"text past 4 KiB":   strings.Repeat(" ", 4096) + fromFile,
		"odd UTF-16 rubble": "\xFF\xFE\x00\xD8\x01",
	}
	for name, content := range tests {
		t.Run(name, func(t *testing.T) {
			plugin, channel := t.TempDir(), t.TempDir()
			writeFile(t, plugin, content)
			writeProfile(t, channel, "0", "default", profileXML(fromProfile))
			expect(t, Options{PluginDir: plugin, Roots: []string{channel}}, fromProfile+" (game profile)")
		})
	}
	t.Run("a folder", func(t *testing.T) {
		plugin, channel := t.TempDir(), t.TempDir()
		if err := os.MkdirAll(filepath.Join(plugin, "data", "passphrase.txt"), 0o755); err != nil {
			t.Fatal(err)
		}
		writeProfile(t, channel, "0", "default", profileXML(fromProfile))
		expect(t, Options{PluginDir: plugin, Roots: []string{channel}}, fromProfile+" (game profile)")
	})
}

func TestFileEncodings(t *testing.T) {
	encode := func(order binary.AppendByteOrder, s string) string {
		var b []byte
		for _, unit := range utf16.Encode([]rune("\uFEFF" + s)) {
			b = order.AppendUint16(b, unit)
		}
		return string(b)
	}
	tests := map[string]string{
		"UTF-8":                        fromFile,
		"UTF-8 with spaces and a line": "  " + fromFile + " \r\n",
		"UTF-8 with mark":              "\xEF\xBB\xBF" + fromFile + "\r\n",
		"UTF-16 LE with mark":          encode(binary.LittleEndian, fromFile+"\r\n"),
		"UTF-16 BE with mark":          encode(binary.BigEndian, fromFile+"\r\n"),
	}
	for name, content := range tests {
		t.Run(name, func(t *testing.T) {
			plugin := t.TempDir()
			writeFile(t, plugin, content)
			expect(t, Options{PluginDir: plugin}, fromFile+" (passphrase.txt)")
		})
	}
}

func TestSameValueOnce(t *testing.T) {
	plugin, channel := t.TempDir(), t.TempDir()
	writeFile(t, plugin, fromFile)
	writeProfile(t, channel, "0", "default", profileXML(fromFile))
	setChanged(t, writeProfile(t, channel, "1", "default", profileXML(fromProfile)), time.Hour)
	setChanged(t, writeProfile(t, channel, "2", "default", profileXML(fromProfile)), 2*time.Hour)
	expect(t, Options{PluginDir: plugin, Roots: []string{channel}},
		fromFile+" (passphrase.txt)", fromProfile+" (game profile)")
}

func TestProfilesNewestFirst(t *testing.T) {
	live, ptu := t.TempDir(), t.TempDir()
	setChanged(t, writeProfile(t, live, "0", "default", profileXML("third")), 3*time.Hour)
	setChanged(t, writeProfile(t, live, "0", "other", profileXML("first")), time.Hour)
	setChanged(t, writeProfile(t, live, "1", "default", profileXML("fourth")), 4*time.Hour)
	setChanged(t, writeProfile(t, ptu, "0", "default", profileXML("second")), 2*time.Hour)
	setChanged(t, writeProfile(t, ptu, "1", "default", "<Attributes"), time.Minute)
	expect(t, Options{PluginDir: t.TempDir(), Roots: []string{live, filepath.Join(live, "missing"), ptu}},
		"first (game profile)", "second (game profile)", "third (game profile)", "fourth (game profile)")
}

func TestGameFolder(t *testing.T) {
	install, elsewhere := t.TempDir(), t.TempDir()
	live := filepath.Join(install, "LIVE")
	writeProfile(t, live, "0", "default", profileXML("from-live"))
	writeProfile(t, elsewhere, "0", "default", profileXML("from-elsewhere"))
	exe := filepath.Join(live, "Bin64", "StarCitizen.exe")

	t.Run("the running game's folder only", func(t *testing.T) {
		expect(t, Options{PluginDir: t.TempDir(), Game: Game{Running: true, Exe: exe}, Roots: []string{elsewhere}},
			"from-live (game profile)")
	})
	t.Run("the default folders when its path is unknown", func(t *testing.T) {
		expect(t, Options{PluginDir: t.TempDir(), Game: Game{Running: true}, Roots: []string{elsewhere}},
			"from-elsewhere (game profile)")
	})
	t.Run("upper-case folders", func(t *testing.T) {
		channel := t.TempDir()
		write(t, filepath.Join(channel, "USER", "CLIENT", "0", "PROFILES", "DEFAULT", "ATTRIBUTES.XML"), profileXML("from-upper"))
		expect(t, Options{PluginDir: t.TempDir(), Roots: []string{channel}}, "from-upper (game profile)")
	})
}

func TestNothingFound(t *testing.T) {
	channel := t.TempDir()
	writeProfile(t, channel, "0", "default", profileXML(""))
	exe := filepath.Join(channel, "Bin64", "StarCitizen.exe")
	tests := []struct {
		name string
		game Game
		want error
	}{
		{"not running", Game{}, ErrNoGame},
		{"running, folder unknown", Game{Running: true}, ErrNoGameFolder},
		{"running, folder known", Game{Running: true, Exe: exe}, ErrNoPassphrase},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			found, err := Find(Options{PluginDir: t.TempDir(), Game: tt.game, Roots: []string{channel}})
			if len(found) != 0 || err == nil || !errors.Is(err, tt.want) {
				t.Errorf("got %d candidates and error %v, want none and %v", len(found), err, tt.want)
			}
		})
	}
}

func TestDefaultRoots(t *testing.T) {
	const install = `C:\Program Files\Roberts Space Industries\StarCitizen\`
	want := []string{install + "LIVE", install + "PTU", install + "EPTU"}
	if !slices.Equal(DefaultRoots, want) {
		t.Errorf("got %q, want %q", DefaultRoots, want)
	}
}

func TestFromProfileXML(t *testing.T) {
	written, err := os.ReadFile(filepath.Join("testdata", "attributes.xml"))
	if err != nil {
		t.Fatal(err)
	}
	filler := "<Attributes><!--" + strings.Repeat("x", 2<<20) + "-->"
	tests := []struct{ name, xml, want string }{
		{"found, no XML declaration", string(written), fromFile},
		{"XML declaration", `<?xml version="1.0" encoding="utf-8"?>` + profileXML(fromFile), fromFile},
		{"deeper, other attributes", `<A><B><Attr x="1" value="canal" name="GameTelemetryPassphrase"></Attr></B></A>`, "canal"},
		{"escaped", profileXML("canal&amp;iris"), "canal&iris"},
		{"spaces around", profileXML(" canal "), "canal"},
		{"other attribute only", `<Attributes><Attr name="Other" value="canal"/></Attributes>`, ""},
		{"other element", `<Attributes><Other name="GameTelemetryPassphrase" value="canal"/></Attributes>`, ""},
		{"no value", `<Attributes><Attr name="GameTelemetryPassphrase"/></Attributes>`, ""},
		{"blank", profileXML("  "), ""},
		{"not usable", profileXML("pilot-é"), ""},
		{"empty", "", ""},
		{"cut off", `<Attributes><Attr name="GameTelemetryPassphrase" value="can`, ""},
		{"malformed", `<Attributes></Attr><<` + profileXML(fromFile), ""},
		{"past 1 MiB", filler + profileXML(fromFile) + "</Attributes>", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := FromProfileXML(strings.NewReader(tt.xml))
			if got != tt.want || ok != (tt.want != "") {
				t.Errorf("got %q, %v, want %q", got, ok, tt.want)
			}
		})
	}
	t.Run("reads 1 MiB at most", func(t *testing.T) {
		r := strings.NewReader(filler)
		FromProfileXML(r)
		if read := len(filler) - r.Len(); read != 1<<20 {
			t.Errorf("read %d bytes, want 1 MiB", read)
		}
	})
}

func TestValid(t *testing.T) {
	tests := []struct {
		text string
		want bool
	}{
		{"canal-iris-diamond", true},
		{"canal iris ~!", true},
		{"x", true},
		{strings.Repeat("a", 128), true},
		{"", false},
		{" ", false},
		{" x", false},
		{"x ", false},
		{strings.Repeat("a", 129), false},
		{"pilot-é", false},
		{"a\nb", false},
		{"a\x7fb", false},
	}
	for _, tt := range tests {
		if got := Valid(tt.text); got != tt.want {
			t.Errorf("Valid(%q) = %v, want %v", tt.text, got, tt.want)
		}
	}
}

type refusedError struct{ secret Secret }

func (e refusedError) Error() string { return fmt.Sprintf("refused: %v", e.secret) }

func TestSecretIsHidden(t *testing.T) {
	secret := NewSecret(fromFile)
	if got := secret.Reveal(); got != fromFile {
		t.Fatalf("Reveal() = %q, want %q", got, fromFile)
	}
	if got := (Secret{}).Reveal(); got != "" {
		t.Errorf("Reveal() of the zero value = %q, want nothing", got)
	}

	candidate := Candidate{Secret: secret, Source: SourceFile}
	type unexported struct{ secret Secret }
	values := map[string]any{
		"secret":     secret,
		"pointer":    &secret,
		"candidate":  candidate,
		"candidates": []Candidate{candidate},
		"unexported": unexported{secret},
		"behind one": &unexported{secret},
		"error":      fmt.Errorf("wrapped: %w", refusedError{secret}),
		"error text": fmt.Errorf("wrapped: %v", candidate),
	}
	for name, v := range values {
		for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%d", "%p"} {
			shown := fmt.Sprintf(verb, v)
			if strings.Contains(shown, fromFile) || strings.Contains(shown, fmt.Sprintf("%x", fromFile)) {
				t.Errorf("%s with %s shows the passphrase", name, verb)
			}
		}
		shown, err := json.Marshal(v)
		if err != nil {
			t.Errorf("%s as JSON: %v", name, err)
		}
		if strings.Contains(string(shown), fromFile) {
			t.Errorf("%s as JSON shows the passphrase", name)
		}
	}

	text, err := secret.MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	for name, got := range map[string]string{
		"String":      secret.String(),
		"GoString":    secret.GoString(),
		"Format":      fmt.Sprintf("%#v", secret),
		"MarshalText": string(text),
	} {
		if got != "(hidden)" {
			t.Errorf("%s gives %q, want (hidden)", name, got)
		}
	}
}

// It looks at the real process list, so it says nothing about what it found.
func TestRunningGame(t *testing.T) {
	if game := RunningGame(); game.Exe != "" && !game.Running {
		t.Error("a path without a running game")
	}
}

func FuzzFromProfileXML(f *testing.F) {
	f.Add([]byte(profileXML(fromFile)))
	f.Add([]byte(profileXML("canal&#x2d;iris")))
	f.Add([]byte(`<?xml version="1.0" encoding="utf-16"?><Attributes/>`))
	f.Add([]byte(`<!DOCTYPE a [<!ENTITY b "c">]><Attr name="GameTelemetryPassphrase" value="&b;"/>`))
	f.Add([]byte(`</Attr><<`))
	f.Fuzz(func(t *testing.T, data []byte) {
		p, ok := FromProfileXML(bytes.NewReader(data))
		if ok != Valid(p) {
			t.Errorf("got %q, %v", p, ok)
		}
	})
}
