package passphrase

import (
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// process is a program in the process list. Only for the game are started and
// path filled in, and then only when Windows gives them.
type process struct {
	name    string
	started time.Time
	path    string
}

// RunningGame looks for the game in the process list. When it runs more than
// once, the one started last counts.
func RunningGame() Game {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return Game{}
	}
	defer windows.CloseHandle(snapshot)

	var list []process
	entry := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		p := process{name: windows.UTF16ToString(entry.ExeFile[:])}
		if isGame(p.name) {
			p.started, p.path = processDetails(entry.ProcessID)
		}
		list = append(list, p)
	}
	return newestGame(list)
}

func isGame(name string) bool { return strings.EqualFold(name, "StarCitizen.exe") }

// newestGame picks the game that started last; one with an unknown start
// counts as the oldest.
func newestGame(list []process) Game {
	var game Game
	var newest time.Time
	for _, p := range list {
		if isGame(p.name) && (!game.Running || p.started.After(newest)) {
			game = Game{Running: true, Exe: p.path}
			newest = p.started
		}
	}
	return game
}

// processDetails gives a process's start and the full path of its program,
// or zero values for what cannot be read. It asks for the least access there
// is and never for more: the game runs beside an anti-cheat.
func processDetails(pid uint32) (started time.Time, path string) {
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return time.Time{}, ""
	}
	defer windows.CloseHandle(handle)

	var created, exited, kernel, user windows.Filetime
	if windows.GetProcessTimes(handle, &created, &exited, &kernel, &user) == nil {
		started = time.Unix(0, created.Nanoseconds())
	}
	buffer := make([]uint16, windows.MAX_LONG_PATH)
	size := uint32(len(buffer))
	if windows.QueryFullProcessImageName(handle, 0, &buffer[0], &size) == nil {
		path = windows.UTF16ToString(buffer[:size])
	}
	return started, path
}
