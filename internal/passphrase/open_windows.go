package passphrase

import (
	"os"

	"golang.org/x/sys/windows"
)

// openShared opens a file for reading and lets other programs write, rename
// and delete it meanwhile, and replace it with ReplaceFile. os.Open allows
// only the first, so that the game could fail to save its profile. Moving
// another file over an open one fails either way: keep it open briefly. The
// file has no name, so that no error holds the path.
func openShared(path string) (*os.File, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	const noPathInErrors = ""
	const share = windows.FILE_SHARE_READ | windows.FILE_SHARE_WRITE | windows.FILE_SHARE_DELETE
	handle, err := windows.CreateFile(name, windows.GENERIC_READ, share, nil,
		windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(handle), noPathInErrors), nil
}
