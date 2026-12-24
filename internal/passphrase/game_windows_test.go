package passphrase

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNewestGame(t *testing.T) {
	early := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	late := early.Add(time.Hour)
	tests := []struct {
		name string
		list []process
		want Game
	}{
		{"empty list", nil, Game{}},
		{"other programs", []process{{"explorer.exe", late, `C:\explorer.exe`}, {"StarCitizen_Launcher.exe", late, `C:\l.exe`}}, Game{}},
		{"any letter case", []process{{"STARCITIZEN.EXE", early, `C:\a`}}, Game{Running: true, Exe: `C:\a`}},
		{"newest last", []process{{"StarCitizen.exe", early, `C:\a`}, {"StarCitizen.exe", late, `C:\b`}}, Game{Running: true, Exe: `C:\b`}},
		{"newest first", []process{{"StarCitizen.exe", late, `C:\b`}, {"StarCitizen.exe", early, `C:\a`}}, Game{Running: true, Exe: `C:\b`}},
		{"nothing readable", []process{{name: "StarCitizen.exe"}}, Game{Running: true}},
		{"newest has no path", []process{{"StarCitizen.exe", early, `C:\a`}, {"StarCitizen.exe", late, ""}}, Game{Running: true}},
		{"unreadable beside readable", []process{{"StarCitizen.exe", early, `C:\a`}, {name: "StarCitizen.exe"}}, Game{Running: true, Exe: `C:\a`}},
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
