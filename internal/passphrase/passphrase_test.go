package passphrase

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
	"unicode/utf16"
)

// All passphrases in these tests are made up.
const (
	fromFile    = "canal-iris-diamond"
	fromProfile = "pilot-comet-harbor"
)

// gameWithUnknownPath is a game that runs from an unknown folder, so that FallbackChannels count.
var gameWithUnknownPath = Game{Running: true}

// The helpers fail with fixed texts: a path can hold a user name.

func write(t *testing.T, path, content string) string {
	t.Helper()
	if os.MkdirAll(filepath.Dir(path), 0o755) != nil || os.WriteFile(path, []byte(content), 0o644) != nil {
		t.Fatal("cannot write a test file")
	}
	return path
}

func makeFolder(t *testing.T, path string) {
	t.Helper()
	if os.MkdirAll(path, 0o755) != nil {
		t.Fatal("cannot make a test folder")
	}
}

func writeFile(t *testing.T, pluginDir, content string) {
	t.Helper()
	write(t, filepath.Join(pluginDir, "data", "passphrase.txt"), content)
}

// profilePath uses the lower-case folder names of a real install.
func profilePath(channel, client, profile string) string {
	return filepath.Join(channel, "user", "client", client, "Profiles", profile, "attributes.xml")
}

// writeProfile writes a profile that last changed an hour ago.
func writeProfile(t *testing.T, channel, client, profile, content string) string {
	t.Helper()
	path := write(t, profilePath(channel, client, profile), content)
	setChanged(t, path, time.Hour)
	return path
}

func profileXML(value string) string {
	return `<Attributes Version="35"><Attr name="GameTelemetryPassphrase" value="` + value + `"/></Attributes>`
}

var testStart = time.Now()

// setChanged gives a file the same time for the same ago.
func setChanged(t *testing.T, path string, ago time.Duration) {
	t.Helper()
	setTime(t, path, testStart.Add(-ago))
}

func setTime(t *testing.T, path string, when time.Time) {
	t.Helper()
	if os.Chtimes(path, when, when) != nil {
		t.Fatal("cannot set the time of a test file")
	}
}

// expect checks the candidates, written as "value (source)", in order.
func expect(t *testing.T, f *Finder, o Options, want ...string) {
	t.Helper()
	found, err := f.Find(o)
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
	expect(t, new(Finder), Options{PluginDir: plugin, Game: gameWithUnknownPath, FallbackChannels: []string{channel}},
		fromFile+" (passphrase.txt)", fromProfile+" (game profile)")
}

func TestBlankFileIsSkipped(t *testing.T) {
	tests := []struct {
		name, content string
		ignored       bool
	}{
		{"empty", "", false},
		{"white space", " \r\n\t\r\n", false},
		{"only a mark", "\xEF\xBB\xBF", false},
		{"nothing in the first 4 KiB", strings.Repeat(" ", 4096) + fromFile, false},
		{"too long", strings.Repeat("a", 129), true},
		{"two lines", "canal\r\niris", true},
		{"other letters", "pilot-é", true},
		{"UTF-16, no mark", "c\x00a\x00n\x00a\x00l\x00", true},
		{"odd UTF-16 rubble", "\xFF\xFE\x00\xD8\x01", true},
	}
	check := func(t *testing.T, plugin string, ignored bool) {
		t.Helper()
		channel := t.TempDir()
		writeProfile(t, channel, "0", "default", profileXML(fromProfile))
		var f Finder
		expect(t, &f, Options{PluginDir: plugin, Game: gameWithUnknownPath, FallbackChannels: []string{channel}}, fromProfile+" (game profile)")
		if got := f.FileIgnored(plugin); got != ignored {
			t.Errorf("FileIgnored = %v, want %v", got, ignored)
		}
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plugin := t.TempDir()
			writeFile(t, plugin, tt.content)
			check(t, plugin, tt.ignored)
		})
	}
	t.Run("missing", func(t *testing.T) { check(t, t.TempDir(), false) })
	t.Run("a folder", func(t *testing.T) {
		plugin := t.TempDir()
		makeFolder(t, filepath.Join(plugin, "data", "passphrase.txt"))
		check(t, plugin, true)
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
			var f Finder
			expect(t, &f, Options{PluginDir: plugin}, fromFile+" (passphrase.txt)")
			if f.FileIgnored(plugin) {
				t.Error("FileIgnored = true, want false")
			}
		})
	}
}

func TestSameValueOnce(t *testing.T) {
	plugin, channel := t.TempDir(), t.TempDir()
	writeFile(t, plugin, fromFile)
	writeProfile(t, channel, "0", "default", profileXML(fromFile))
	writeProfile(t, channel, "1", "default", profileXML(fromProfile))
	setChanged(t, writeProfile(t, channel, "2", "default", profileXML(fromProfile)), 2*time.Hour)
	expect(t, new(Finder), Options{PluginDir: plugin, Game: gameWithUnknownPath, FallbackChannels: []string{channel}},
		fromFile+" (passphrase.txt)", fromProfile+" (game profile)")
}

func TestProfilesNewestFirst(t *testing.T) {
	live, ptu := t.TempDir(), t.TempDir()
	setChanged(t, writeProfile(t, live, "0", "default", profileXML("third")), 3*time.Hour)
	writeProfile(t, live, "0", "other", profileXML("first"))
	setChanged(t, writeProfile(t, live, "1", "default", profileXML("fourth")), 4*time.Hour)
	setChanged(t, writeProfile(t, ptu, "0", "default", profileXML("second")), 2*time.Hour)
	setChanged(t, writeProfile(t, ptu, "1", "default", "<Attributes"), time.Minute)
	expect(t, new(Finder), Options{PluginDir: t.TempDir(), Game: gameWithUnknownPath, FallbackChannels: []string{live, filepath.Join(live, "missing"), ptu}},
		"first (game profile)", "second (game profile)", "third (game profile)", "fourth (game profile)")
}

func TestSixteenProfilesAtMost(t *testing.T) {
	channel := t.TempDir()
	var want []string
	for i := range 20 {
		value := fmt.Sprintf("pilot-%d", i)
		setChanged(t, writeProfile(t, channel, fmt.Sprint(i), "default", profileXML(value)), time.Duration(i+1)*time.Hour)
		if i < 16 {
			want = append(want, value+" (game profile)")
		}
	}
	expect(t, new(Finder), Options{PluginDir: t.TempDir(), Game: gameWithUnknownPath, FallbackChannels: []string{channel}}, want...)
}

func TestOddProfiles(t *testing.T) {
	channel := t.TempDir()
	write(t, filepath.Join(channel, "user", "client", "0"), "a file")
	makeFolder(t, profilePath(channel, "1", "default"))
	write(t, filepath.Join(channel, "user", "client", "2", "Profiles", "loose.txt"), "a file")
	o := Options{PluginDir: t.TempDir(), Game: gameWithUnknownPath, FallbackChannels: []string{channel}}
	if _, err := new(Finder).Find(o); !errors.Is(err, ErrNoGameFolder) {
		t.Errorf("got error %v, want %v", err, ErrNoGameFolder)
	}
	writeProfile(t, channel, "2", "default", profileXML(fromProfile))
	expect(t, new(Finder), o, fromProfile+" (game profile)")
}

// A loose file is not listed as a folder, so that it is not opened as one.
func TestEveryFolder(t *testing.T) {
	folder := t.TempDir()
	write(t, filepath.Join(folder, "loose.txt"), "a file")
	makeFolder(t, filepath.Join(folder, "0"))
	paths, readable := children([]string{folder}, "*")
	if len(paths) != 1 || filepath.Base(paths[0]) != "0" || !readable {
		t.Errorf("got %d folders, readable %v, want only the folder 0", len(paths), readable)
	}
}

func TestLinkedFolderCounts(t *testing.T) {
	channel, elsewhere := t.TempDir(), t.TempDir()
	writeProfile(t, elsewhere, "0", "default", profileXML(fromProfile))
	makeFolder(t, filepath.Join(channel, "user", "client"))
	target := filepath.Join(elsewhere, "user", "client", "0")
	link := filepath.Join(channel, "user", "client", "0")
	if runtime.GOOS == "windows" {
		if exec.Command("cmd", "/c", "mklink", "/J", link, target).Run() != nil {
			t.Fatal("cannot make a junction")
		}
	} else if os.Symlink(target, link) != nil {
		t.Fatal("cannot make a link")
	}
	expect(t, new(Finder), Options{PluginDir: t.TempDir(), Game: gameWithUnknownPath, FallbackChannels: []string{channel}}, fromProfile+" (game profile)")
}

func TestGameFolder(t *testing.T) {
	install, elsewhere := t.TempDir(), t.TempDir()
	live := filepath.Join(install, "LIVE")
	writeProfile(t, live, "0", "default", profileXML("from-live"))
	writeProfile(t, elsewhere, "0", "default", profileXML("from-elsewhere"))
	exe := filepath.Join(live, "Bin64", "StarCitizen.exe")

	t.Run("the running game's folder only", func(t *testing.T) {
		expect(t, new(Finder), Options{PluginDir: t.TempDir(), Game: Game{Running: true, Exe: exe}, FallbackChannels: []string{elsewhere}},
			"from-live (game profile)")
	})
	t.Run("the default folders when its path is unknown", func(t *testing.T) {
		expect(t, new(Finder), Options{PluginDir: t.TempDir(), Game: gameWithUnknownPath, FallbackChannels: []string{elsewhere}},
			"from-elsewhere (game profile)")
	})
	t.Run("upper-case folders", func(t *testing.T) {
		channel := t.TempDir()
		path := write(t, filepath.Join(channel, "USER", "CLIENT", "0", "PROFILES", "DEFAULT", "ATTRIBUTES.XML"), profileXML("from-upper"))
		setChanged(t, path, time.Hour)
		expect(t, new(Finder), Options{PluginDir: t.TempDir(), Game: gameWithUnknownPath, FallbackChannels: []string{channel}}, "from-upper (game profile)")
	})
}

func TestNothingFound(t *testing.T) {
	blank, bare := t.TempDir(), t.TempDir()
	writeProfile(t, blank, "0", "default", profileXML(""))
	fileAsFolder := t.TempDir()
	write(t, filepath.Join(fileAsFolder, "user", "client"), "a file")
	empty := t.TempDir()
	makeFolder(t, filepath.Join(empty, "user", "client"))
	exe := func(channel string) Game {
		return Game{Running: true, Exe: filepath.Join(channel, "Bin64", "StarCitizen.exe")}
	}
	tests := []struct {
		name     string
		game     Game
		channels []string
		want     error
	}{
		{"not running", Game{}, []string{blank}, ErrNoGame},
		{"running, path unknown", gameWithUnknownPath, []string{blank}, ErrNoGameFolder},
		{"running, path unknown, no channels", gameWithUnknownPath, nil, ErrNoGameFolder},
		{"running, no passphrase in the profile", exe(blank), nil, ErrNoPassphrase},
		{"running, no profile yet", exe(empty), nil, ErrNoPassphrase},
		{"running, no client folder", exe(bare), []string{blank}, ErrNoGameFolder},
		{"running, a file as client folder", exe(fileAsFolder), nil, ErrNoGameFolder},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			found, err := new(Finder).Find(Options{PluginDir: t.TempDir(), Game: tt.game, FallbackChannels: tt.channels})
			if len(found) != 0 || err == nil || !errors.Is(err, tt.want) {
				t.Errorf("got %d candidates and error %v, want none and %v", len(found), err, tt.want)
			}
		})
	}
}

// countingFinder also gives the number of times it opened a profile.
func countingFinder() (*Finder, *int) {
	opened := new(int)
	return &Finder{open: func(path string) (*os.File, error) {
		if filepath.Base(path) == "attributes.xml" {
			*opened++
		}
		return openShared(path)
	}}, opened
}

func TestErrorsHoldNoPath(t *testing.T) {
	blank, unreadable := t.TempDir(), t.TempDir()
	writeProfile(t, blank, "0", "default", profileXML(""))
	unreadablePath := writeProfile(t, unreadable, "0", "default", profileXML(fromProfile))
	exe := func(channel string) string { return filepath.Join(channel, "Bin64", "StarCitizen.exe") }
	for name, game := range map[string]Game{
		"not running":        {},
		"unknown path":       {Running: true},
		"no passphrase":      {Running: true, Exe: exe(blank)},
		"missing folder":     {Running: true, Exe: exe(filepath.Join(blank, "missing"))},
		"unreadable profile": {Running: true, Exe: exe(unreadable)},
	} {
		f := &Finder{open: func(path string) (*os.File, error) {
			if path == unreadablePath {
				return nil, &os.PathError{Op: "open", Path: path, Err: os.ErrPermission}
			}
			return openShared(path)
		}}
		_, err := f.Find(Options{PluginDir: t.TempDir(), Game: game})
		if err != ErrNoGame && err != ErrNoPassphrase && err != ErrNoGameFolder {
			t.Errorf("%s: an error that is not one of the three fixed ones", name)
		}
	}
}

func TestProfileIsClosedAfterReading(t *testing.T) {
	channel := t.TempDir()
	writeProfile(t, channel, "0", "default", profileXML(fromProfile))
	var opened *os.File
	f := &Finder{open: func(path string) (*os.File, error) {
		file, err := openShared(path)
		if filepath.Base(path) == "attributes.xml" {
			opened = file
		}
		return file, err
	}}
	expect(t, f, Options{PluginDir: t.TempDir(), Game: gameWithUnknownPath, FallbackChannels: []string{channel}}, fromProfile+" (game profile)")
	if !errors.Is(opened.Close(), os.ErrClosed) {
		t.Error("the profile is still open")
	}
}

func expectOpened(t *testing.T, opened *int, want int) {
	t.Helper()
	if *opened != want {
		t.Errorf("profiles opened %d times, want %d", *opened, want)
	}
}

func TestGameOffLeavesProfilesAlone(t *testing.T) {
	plugin, channel := t.TempDir(), t.TempDir()
	writeProfile(t, channel, "0", "default", profileXML(fromProfile))
	f, opened := countingFinder()
	off := Options{PluginDir: plugin, FallbackChannels: []string{channel}}
	if found, err := f.Find(off); len(found) != 0 || !errors.Is(err, ErrNoGame) {
		t.Errorf("got %d candidates and error %v, want none and %v", len(found), err, ErrNoGame)
	}
	writeFile(t, plugin, fromFile)
	expect(t, f, off, fromFile+" (passphrase.txt)")
	expectOpened(t, opened, 0)

	on := off
	on.Game = gameWithUnknownPath
	expect(t, f, on, fromFile+" (passphrase.txt)", fromProfile+" (game profile)")
	expect(t, f, off, fromFile+" (passphrase.txt)")
}

func TestUnchangedProfileIsOpenedOnce(t *testing.T) {
	channel := t.TempDir()
	writeProfile(t, channel, "0", "default", profileXML(fromProfile))
	writeProfile(t, channel, "1", "default", profileXML(""))
	f, opened := countingFinder()
	for range 3 {
		expect(t, f, Options{PluginDir: t.TempDir(), Game: gameWithUnknownPath, FallbackChannels: []string{channel}}, fromProfile+" (game profile)")
	}
	expectOpened(t, opened, 2)
}

func TestChangedProfileIsReadAgain(t *testing.T) {
	channel := t.TempDir()
	o := Options{PluginDir: t.TempDir(), Game: gameWithUnknownPath, FallbackChannels: []string{channel}}
	f, opened := countingFinder()
	for i, step := range []struct {
		name, value string
		ago         time.Duration
	}{
		{"first read", "canal", 3 * time.Hour},
		{"same size, other time", "comet", 2 * time.Hour},
		{"other size, same time", "comet-two", 2 * time.Hour},
	} {
		t.Run(step.name, func(t *testing.T) {
			setChanged(t, writeProfile(t, channel, "0", "default", profileXML(step.value)), step.ago)
			expect(t, f, o, step.value+" (game profile)")
			expectOpened(t, opened, i+1)
		})
	}
}

// The tests on young files run on a clock that stands still.

func TestYoungProfileIsReadAgain(t *testing.T) {
	for _, tt := range []struct {
		ago               time.Duration
		openedInTwoRounds int
	}{
		{2*time.Second - time.Millisecond, 2},
		{2 * time.Second, 1},
	} {
		t.Run(tt.ago.String(), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				channel := t.TempDir()
				setTime(t, writeProfile(t, channel, "0", "default", profileXML(fromProfile)), time.Now().Add(-tt.ago))
				f, opened := countingFinder()
				for range 2 {
					expect(t, f, Options{PluginDir: t.TempDir(), Game: gameWithUnknownPath, FallbackChannels: []string{channel}}, fromProfile+" (game profile)")
				}
				expectOpened(t, opened, tt.openedInTwoRounds)
			})
		})
	}
}

func TestFreshProfileStaysClosed(t *testing.T) {
	for _, tt := range []struct {
		name   string
		ago    time.Duration
		opened int
	}{
		{"just now", 0, 0},
		{"499 ms old", 499 * time.Millisecond, 0},
		{"500 ms old", 500 * time.Millisecond, 1},
		{"600 ms old", 600 * time.Millisecond, 1},
		{"an hour in the future", -time.Hour, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				channel := t.TempDir()
				setTime(t, writeProfile(t, channel, "0", "default", profileXML(fromProfile)), time.Now().Add(-tt.ago))
				f, opened := countingFinder()
				found, _ := f.Find(Options{PluginDir: t.TempDir(), Game: gameWithUnknownPath, FallbackChannels: []string{channel}})
				if len(found) != tt.opened {
					t.Errorf("got %d candidates, want %d", len(found), tt.opened)
				}
				expectOpened(t, opened, tt.opened)
			})
		})
	}
}

func TestFreshProfileKeepsOldResult(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		channel := t.TempDir()
		o := Options{PluginDir: t.TempDir(), Game: gameWithUnknownPath, FallbackChannels: []string{channel}}
		f, opened := countingFinder()
		setTime(t, writeProfile(t, channel, "0", "default", profileXML("canal")), time.Now().Add(-time.Hour))
		expect(t, f, o, "canal (game profile)")

		setTime(t, writeProfile(t, channel, "0", "default", profileXML("comet-two")), time.Now())
		for range 2 {
			expect(t, f, o, "canal (game profile)")
		}
		expectOpened(t, opened, 1)

		time.Sleep(600 * time.Millisecond)
		expect(t, f, o, "comet-two (game profile)")
		expectOpened(t, opened, 2)
	})
}

func TestSecondSaveKeepsLastResult(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		channel := t.TempDir()
		o := Options{PluginDir: t.TempDir(), Game: gameWithUnknownPath, FallbackChannels: []string{channel}}
		f := new(Finder)
		save := func(value string) {
			setTime(t, writeProfile(t, channel, "0", "default", profileXML(value)), time.Now())
		}
		save("canal")
		time.Sleep(600 * time.Millisecond)
		expect(t, f, o, "canal (game profile)")
		save("comet")
		expect(t, f, o, "canal (game profile)")
	})
}

func TestUnreadableChangeKeepsLastResult(t *testing.T) {
	channel := t.TempDir()
	o := Options{PluginDir: t.TempDir(), Game: gameWithUnknownPath, FallbackChannels: []string{channel}}
	f := new(Finder)
	setChanged(t, writeProfile(t, channel, "0", "default", profileXML("canal")), 2*time.Hour)
	expect(t, f, o, "canal (game profile)")

	writeProfile(t, channel, "0", "default", profileXML("comet"))
	f.open = refuseToOpen
	expect(t, f, o, "canal (game profile)")
	f.open = nil
	expect(t, f, o, "comet (game profile)")
}

func TestFutureProfileIsOpenedOnce(t *testing.T) {
	channel := t.TempDir()
	setChanged(t, writeProfile(t, channel, "0", "default", profileXML(fromProfile)), -time.Hour)
	f, opened := countingFinder()
	for range 3 {
		expect(t, f, Options{PluginDir: t.TempDir(), Game: gameWithUnknownPath, FallbackChannels: []string{channel}}, fromProfile+" (game profile)")
	}
	expectOpened(t, opened, 1)
}

func TestForgetReadsAnUnchangedProfileAgain(t *testing.T) {
	channel := t.TempDir()
	writeProfile(t, channel, "0", "default", profileXML(fromProfile))
	o := Options{PluginDir: t.TempDir(), Game: gameWithUnknownPath, FallbackChannels: []string{channel}}
	f, opened := countingFinder()
	f.Forget()
	expect(t, f, o, fromProfile+" (game profile)")
	f.Forget()
	expect(t, f, o, fromProfile+" (game profile)")
	expectOpened(t, opened, 2)
}

func refuseToOpen(string) (*os.File, error) { return nil, os.ErrPermission }

func TestOneUnreadableProfile(t *testing.T) {
	channel := t.TempDir()
	unreadable := writeProfile(t, channel, "0", "default", profileXML(fromProfile))
	writeProfile(t, channel, "1", "default", profileXML(""))
	o := Options{PluginDir: t.TempDir(), Game: Game{Running: true, Exe: filepath.Join(channel, "Bin64", "StarCitizen.exe")}}
	f := &Finder{open: func(path string) (*os.File, error) {
		if path == unreadable {
			return refuseToOpen(path)
		}
		return openShared(path)
	}}
	if _, err := f.Find(o); !errors.Is(err, ErrNoGameFolder) {
		t.Errorf("got error %v, want %v", err, ErrNoGameFolder)
	}
	setChanged(t, writeProfile(t, channel, "1", "default", profileXML("canal")), 2*time.Hour)
	expect(t, f, o, "canal (game profile)")
}

func TestFailedReadIsTriedAgain(t *testing.T) {
	failures := map[string]func(path string) (*os.File, error){
		"open": refuseToOpen,
		"read": func(path string) (*os.File, error) {
			file, err := openShared(path)
			if err == nil {
				file.Close()
			}
			return file, err
		},
	}
	for name, fail := range failures {
		t.Run(name, func(t *testing.T) {
			channel := t.TempDir()
			writeProfile(t, channel, "0", "default", profileXML(fromProfile))
			exe := filepath.Join(channel, "Bin64", "StarCitizen.exe")
			o := Options{PluginDir: t.TempDir(), Game: Game{Running: true, Exe: exe}}
			f := &Finder{open: fail}
			if _, err := f.Find(o); !errors.Is(err, ErrNoGameFolder) {
				t.Errorf("got error %v, want %v", err, ErrNoGameFolder)
			}
			f.open = nil
			expect(t, f, o, fromProfile+" (game profile)")
		})
	}
}

func TestUnlistedProfileIsForgotten(t *testing.T) {
	channel := t.TempDir()
	on := Options{PluginDir: t.TempDir(), Game: gameWithUnknownPath, FallbackChannels: []string{channel}}
	off := Options{PluginDir: on.PluginDir}
	f, opened := countingFinder()
	path := writeProfile(t, channel, "0", "default", profileXML(fromProfile))
	setChanged(t, path, time.Hour)
	expect(t, f, on, fromProfile+" (game profile)")

	f.Find(off)
	expect(t, f, on, fromProfile+" (game profile)")
	expectOpened(t, opened, 2)

	if os.Remove(path) != nil {
		t.Fatal("cannot remove a test file")
	}
	f.Find(on)
	writeProfile(t, channel, "0", "default", profileXML(fromProfile))
	expect(t, f, on, fromProfile+" (game profile)")
	expectOpened(t, opened, 3)
}

func TestDefaultChannels(t *testing.T) {
	const install = `C:\Program Files\Roberts Space Industries\StarCitizen\`
	want := []string{install + "LIVE", install + "PTU", install + "EPTU"}
	if !slices.Equal(DefaultChannels, want) {
		t.Errorf("got %q, want %q", DefaultChannels, want)
	}
}

func TestFromProfileXML(t *testing.T) {
	written, err := os.ReadFile(filepath.Join("testdata", "attributes.xml"))
	if err != nil {
		t.Fatal("cannot read testdata")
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
		{"unusable before usable", `<A><Attr name="GameTelemetryPassphrase" value=""/>` + profileXML("canal") + profileXML("comet") + `</A>`, "canal"},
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

func TestSecretCannotBeCompared(t *testing.T) {
	if reflect.TypeFor[Secret]().Comparable() {
		t.Error("== compiles, and compares pointers instead of passphrases")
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
	channel := t.TempDir()
	writeProfile(t, channel, "0", "default", profileXML(fromFile))
	var used Finder
	expect(t, &used, Options{PluginDir: t.TempDir(), Game: gameWithUnknownPath, FallbackChannels: []string{channel}}, fromFile+" (game profile)")
	type unexported struct{ secret Secret }
	values := map[string]any{
		"secret":     secret,
		"pointer":    &secret,
		"candidate":  candidate,
		"candidates": []Candidate{candidate},
		"unexported": unexported{secret},
		"behind one": &unexported{secret},
		"finder":     &used,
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
