package passphrase

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestIsGame(t *testing.T) {
	for name, want := range map[string]bool{
		"StarCitizen.exe":          true,
		"STARCITIZEN.EXE":          true,
		"StarCitizen_Launcher.exe": false,
		"explorer.exe":             false,
		"":                         false,
	} {
		if got := isGame(name); got != want {
			t.Errorf("isGame(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestNewestGame(t *testing.T) {
	early := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	late := early.Add(time.Hour)
	const a, b = `C:\LIVE\Bin64\StarCitizen.exe`, `C:\PTU\Bin64\STARCITIZEN.EXE`
	const other = `C:\StarCitizen\explorer.exe`
	tests := []struct {
		name string
		list []process
		want Game
	}{
		{"empty list", nil, Game{}},
		{"one", []process{{early, a}}, Game{Running: true, Exe: a}},
		{"newest last", []process{{early, a}, {late, b}}, Game{Running: true, Exe: b}},
		{"newest first", []process{{late, b}, {early, a}}, Game{Running: true, Exe: b}},
		{"nothing readable", []process{{}}, Game{Running: true}},
		{"newest has no path", []process{{early, a}, {late, ""}}, Game{Running: true}},
		{"unreadable beside readable", []process{{early, a}, {}}, Game{Running: true, Exe: a}},
		{"id used again by another program", []process{{late, other}}, Game{Running: true}},
		{"the same beside the game", []process{{early, a}, {late, other}}, Game{Running: true, Exe: a}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := newestGame(tt.list); got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

// The test's own process stands in for the game. Paths are not printed: they
// can hold a user name.
func TestProcessDetails(t *testing.T) {
	started, path := processDetails(uint32(os.Getpid()))
	if ago := time.Since(started); ago < 0 || ago > time.Hour {
		t.Errorf("started %v ago", ago)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal("own path is unknown")
	}
	got, err := os.Stat(path)
	if err != nil {
		t.Fatal("the path does not exist")
	}
	want, err := os.Stat(exe)
	if err != nil {
		t.Fatal("own program does not exist")
	}
	if !filepath.IsAbs(path) || !os.SameFile(got, want) {
		t.Error("the path is not that of this program")
	}

	started, path = processDetails(0) // the idle process cannot be opened
	if !started.IsZero() || path != "" {
		t.Error("details of a process that cannot be opened")
	}
}
