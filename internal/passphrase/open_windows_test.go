package passphrase

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The game must be able to save its profile while the plugin reads it.
func TestOpenSharedLetsOthersChangeTheFile(t *testing.T) {
	changes := map[string]func(path string) error{
		"remove": os.Remove,
		"rename": func(path string) error { return os.Rename(path, path+".old") },
	}
	for name, change := range changes {
		t.Run(name, func(t *testing.T) {
			path := write(t, filepath.Join(t.TempDir(), "attributes.xml"), fromFile)
			file, err := openShared(path)
			if err != nil {
				t.Fatal("cannot open the file")
			}
			defer file.Close()
			if change(path) != nil {
				t.Error("the open file is in the way")
			}
			if data, err := io.ReadAll(file); err != nil || string(data) != fromFile {
				t.Error("the file cannot be read any more")
			}
		})
	}
}

var replaceFile = windows.NewLazySystemDLL("kernel32.dll").NewProc("ReplaceFileW")

func TestOpenSharedLetsOthersSaveTheFile(t *testing.T) {
	saves := map[string]func(t *testing.T, path string) bool{
		"write": func(_ *testing.T, path string) bool { return os.WriteFile(path, []byte("new"), 0o644) == nil },
		"ReplaceFile": func(t *testing.T, path string) bool {
			old, errOld := windows.UTF16PtrFromString(path)
			replacement, errNew := windows.UTF16PtrFromString(write(t, path+".new", "new"))
			if errOld != nil || errNew != nil {
				t.Fatal("cannot use the path of a test file")
			}
			done, _, _ := replaceFile.Call(uintptr(unsafe.Pointer(old)), uintptr(unsafe.Pointer(replacement)), 0, 0, 0, 0)
			return done != 0
		},
	}
	for name, save := range saves {
		t.Run(name, func(t *testing.T) {
			path := write(t, filepath.Join(t.TempDir(), "attributes.xml"), "old")
			defer openForTest(t, path).Close()
			if !save(t, path) {
				t.Fatal("the open file is in the way")
			}
			if data, err := os.ReadFile(path); err != nil || string(data) != "new" {
				t.Error("the file was not saved")
			}
		})
	}
}

func openForTest(t *testing.T, path string) *os.File {
	t.Helper()
	file, err := openShared(path)
	if err != nil {
		t.Fatal("cannot open the file")
	}
	return file
}

func TestOpenSharedCannotWrite(t *testing.T) {
	file := openForTest(t, write(t, filepath.Join(t.TempDir(), "attributes.xml"), "old"))
	defer file.Close()
	if _, err := file.WriteString("x"); err == nil {
		t.Error("the file can be written")
	}
}

func TestReadErrorHasNoPath(t *testing.T) {
	folder := t.TempDir()
	file := openForTest(t, write(t, filepath.Join(folder, "attributes.xml"), "old"))
	file.Close()
	if _, err := io.ReadAll(file); err == nil || strings.Contains(err.Error(), folder) {
		t.Error("no error, or one with the path")
	}
}

func TestOpenSharedErrorHasNoPath(t *testing.T) {
	folder := t.TempDir()
	for name, path := range map[string]string{
		"missing":  filepath.Join(folder, "missing.xml"),
		"a folder": folder,
	} {
		_, err := openShared(path)
		if err == nil {
			t.Errorf("%s: opened", name)
		} else if strings.Contains(err.Error(), folder) {
			t.Errorf("%s: the error holds the path", name)
		}
	}
}
