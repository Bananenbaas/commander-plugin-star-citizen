package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func write(t *testing.T, text string, path ...string) {
	t.Helper()
	file := filepath.Join(path...)
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path ...string) string {
	t.Helper()
	text, err := os.ReadFile(filepath.Join(path...))
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

func builtPlugin(t *testing.T) string {
	t.Helper()
	built := filepath.Join(t.TempDir(), pluginID)
	write(t, "name", built, "plugin.toml")
	write(t, "program", built, "sc-plugin.exe")
	write(t, "picture", built, "symbols", "gear.png")
	if err := os.Mkdir(filepath.Join(built, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	return built
}

func describedPlugin(t *testing.T, version string) string {
	t.Helper()
	built := builtPlugin(t)
	info, err := infoOf(version)
	if err != nil {
		t.Fatal(err)
	}
	write(t, string(info), built, infoFile)
	return built
}

func filesInZip(t *testing.T, path string) map[string]string {
	t.Helper()
	archive, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	found := map[string]string{}
	for _, f := range archive.File {
		content, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		text, err := io.ReadAll(content)
		if err != nil {
			t.Fatal(err)
		}
		content.Close()
		if _, twice := found[f.Name]; twice {
			t.Errorf("%s is in the zip twice", f.Name)
		}
		found[f.Name] = string(text)
	}
	return found
}

func TestReleaseHasThreeFiles(t *testing.T) {
	built, to := describedPlugin(t, "v0.1.0"), filepath.Join(t.TempDir(), "new", "release")
	if err := makeRelease("v0.1.0", built, to); err != nil {
		t.Fatal(err)
	}
	found, err := os.ReadDir(to)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range found {
		names = append(names, f.Name())
	}
	if want := []string{"SHA256SUMS.txt", "plugin-release.json", "star-citizen-0.1.0.zip"}; !slices.Equal(names, want) {
		t.Errorf("made %q, want %q", names, want)
	}

	want := `{
  "id": "star-citizen",
  "version": "v0.1.0",
  "min_commander": "` + minCommander + `",
  "zip": "star-citizen-0.1.0.zip"
}
`
	if got := read(t, to, "plugin-release.json"); got != want {
		t.Errorf("plugin-release.json:\n%s\nwant:\n%s", got, want)
	}

	var sums strings.Builder
	for _, name := range []string{"star-citizen-0.1.0.zip", "plugin-release.json"} {
		sum := sha256.Sum256([]byte(read(t, to, name)))
		sums.WriteString(hex.EncodeToString(sum[:]) + "  " + name + "\n")
	}
	if got := read(t, to, "SHA256SUMS.txt"); got != sums.String() {
		t.Errorf("SHA256SUMS.txt:\n%s\nwant:\n%s", got, sums.String())
	}
}

func TestZipHoldsOneFolderWithEveryFile(t *testing.T) {
	built, to := describedPlugin(t, "v1.2.3-beta.1"), t.TempDir()
	if err := makeRelease("v1.2.3-beta.1", built, to); err != nil {
		t.Fatal(err)
	}
	found := filesInZip(t, filepath.Join(to, "star-citizen-1.2.3-beta.1.zip"))
	want := map[string]string{
		"star-citizen/": "", "star-citizen/data/": "", "star-citizen/symbols/": "",
		"star-citizen/plugin.toml": "name", "star-citizen/sc-plugin.exe": "program", "star-citizen/symbols/gear.png": "picture",
		"star-citizen/plugin-release.json": read(t, to, "plugin-release.json"),
	}
	if len(found) != len(want) {
		t.Errorf("%d entries, want %d", len(found), len(want))
	}
	for name, text := range want {
		if got, inZip := found[name]; !inZip || got != text {
			t.Errorf("%s: in the zip %v, with %q", name, inZip, got)
		}
	}
}

func TestVersionInTheZipIsTheTagAndWhatTheProgramSays(t *testing.T) {
	const tag = "v1.2.3"
	built, to := builtPlugin(t), t.TempDir()
	if err := os.Remove(filepath.Join(built, programFile)); err != nil {
		t.Fatal(err)
	}
	build := exec.Command("go", "build", "-C", filepath.Join("..", ".."), "-ldflags", "-X main.version="+tag,
		"-o", filepath.Join(built, programFile), "./cmd/sc-plugin")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if err := describe(built); err != nil {
		t.Fatal(err)
	}
	if err := makeRelease(tag, built, to); err != nil {
		t.Fatal(err)
	}
	found := filesInZip(t, filepath.Join(to, "star-citizen-1.2.3.zip"))
	inZip := found["star-citizen/plugin-release.json"]
	var info releaseInfo
	if err := json.Unmarshal([]byte(inZip), &info); err != nil {
		t.Fatal(err)
	}
	if want := (releaseInfo{"star-citizen", tag, minCommander, "star-citizen-1.2.3.zip"}); info != want {
		t.Errorf("the zip says %+v, want %+v", info, want)
	}
	if outside := read(t, to, "plugin-release.json"); inZip != outside {
		t.Errorf("in the zip:\n%s\noutside it:\n%s", inZip, outside)
	}
	if _, there := found["star-citizen/data/"]; !there {
		t.Error("the zip has no data folder")
	}
	for name := range found {
		if !strings.HasPrefix(name, "star-citizen/") {
			t.Errorf("%s is outside the folder star-citizen", name)
		}
		if strings.HasPrefix(name, "star-citizen/data/") && name != "star-citizen/data/" {
			t.Errorf("%s is in the data folder", name)
		}
	}
}

func TestOnlyOneWordIsTakenAsTheVersion(t *testing.T) {
	for name, tt := range map[string]struct{ output, want string }{
		"a tag":         {"v0.1.0\n", "v0.1.0"},
		"a commit":      {"1069288-dirty\n", "1069288-dirty"},
		"Windows line":  {"v0.1.0\r\n", "v0.1.0"},
		"nothing":       {"", ""},
		"a sentence":    {"SC Link v0.1.0\n", ""},
		"a second line": {"v0.1.0\nmore\n", ""},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := versionIn(tt.output)
			if got != tt.want || (err == nil) != (tt.want != "") {
				t.Errorf("got %q and %v, want %q", got, err, tt.want)
			}
		})
	}
}

func TestWrongReleaseIsRefusedAndNothingIsMade(t *testing.T) {
	for name, tt := range map[string]struct {
		version string
		spoil   func(built, to string)
		want    string
	}{
		"a commit":                  {"c0b8ba7", nil, "not a version"},
		"no v":                      {"0.1.0", nil, "not a version"},
		"after the tag":             {"v0.1.0-3-gc0b8ba7", nil, "not a version"},
		"uncommitted changes":       {"v0.1.0-dirty", nil, "not a version"},
		"another line":              {"v0.1.0\n", nil, "not a version"},
		"a file in data":            {"v0.1.0", func(built, _ string) { write(t, "secret", built, "data", "passphrase.txt") }, "data"},
		"a folder in data":          {"v0.1.0", func(built, _ string) { write(t, "x", built, "data", "deeper", "cache") }, "data"},
		"no program":                {"v0.1.0", func(built, _ string) { os.Remove(filepath.Join(built, "sc-plugin.exe")) }, "sc-plugin.exe"},
		"no manifest":               {"v0.1.0", func(built, _ string) { os.Remove(filepath.Join(built, "plugin.toml")) }, "plugin.toml"},
		"no version file":           {"v0.1.0", func(built, _ string) { os.Remove(filepath.Join(built, infoFile)) }, "plugin-release.json"},
		"built from another commit": {"v0.1.1", nil, "plugin-release.json"},
		"an old release":            {"v0.1.0", func(_, to string) { write(t, "old", to, "old.zip") }, "isn't empty"},
	} {
		t.Run(name, func(t *testing.T) {
			built, to := describedPlugin(t, "v0.1.0"), t.TempDir()
			if tt.spoil != nil {
				tt.spoil(built, to)
			}
			before, _ := os.ReadDir(to)
			err := makeRelease(tt.version, built, to)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("got %v, want something about %q", err, tt.want)
			}
			if after, _ := os.ReadDir(to); len(after) != len(before) {
				t.Errorf("%d files were made", len(after)-len(before))
			}
		})
	}
}

func TestAnotherFolderNameIsRefused(t *testing.T) {
	built := filepath.Join(t.TempDir(), "another")
	write(t, "x", built, "plugin.toml")
	write(t, "x", built, "sc-plugin.exe")
	if err := makeRelease("v0.1.0", built, t.TempDir()); err == nil {
		t.Error("it was taken")
	}
}

func TestReadmesNameTheOldestCommander(t *testing.T) {
	want := "Commander " + strings.TrimPrefix(minCommander, "v") + " or newer"
	for _, path := range []string{"README.md", "dist-files/README.txt", "templates/README.md"} {
		text := read(t, "..", "..", filepath.FromSlash(path))
		if !strings.Contains(text, want) {
			t.Errorf("%s doesn't say %q", path, want)
		}
	}
}
