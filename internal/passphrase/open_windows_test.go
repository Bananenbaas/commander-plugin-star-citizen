package passphrase

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
