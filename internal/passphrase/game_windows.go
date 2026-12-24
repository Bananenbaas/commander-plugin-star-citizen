package passphrase

import (
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const gameProcessAccess = windows.PROCESS_QUERY_LIMITED_INFORMATION

type process struct {
	started time.Time
	path    string
}

func RunningGame() Game {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return Game{}
	}
	defer windows.CloseHandle(snapshot)

	var list []process
	entry := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		if !isGame(windows.UTF16ToString(entry.ExeFile[:])) {
			continue
		}
		started, path := processDetails(entry.ProcessID)
		list = append(list, process{started, path})
	}
	return newestGame(list)
}

func isGame(name string) bool { return strings.EqualFold(name, "StarCitizen.exe") }

func newestGame(list []process) Game {
	var game Game
	var newest time.Time
	for _, p := range list {
		pidWentToAnotherProgram := p.path != "" && !isGame(filepath.Base(p.path))
		if pidWentToAnotherProgram {
			p = process{}
		}
		if !game.Running || p.started.After(newest) {
			game = Game{Running: true, Exe: p.path}
			newest = p.started
		}
	}
	return game
}

func processDetails(pid uint32) (started time.Time, path string) {
	handle, err := windows.OpenProcess(gameProcessAccess, false, pid)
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
