package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/pluginpb"
)

func TestEverySchemaIsGenerated(t *testing.T) {
	var found []string
	err := fs.WalkDir(os.DirFS("../../../proto"), ".", func(path string, _ fs.DirEntry, err error) error {
		if strings.HasSuffix(path, ".proto") {
			found = append(found, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if listed := slices.Sorted(slices.Values(schemas)); !slices.Equal(found, listed) {
		t.Errorf("proto holds %q, schemas lists %q", found, listed)
	}
}

func response(names ...string) *pluginpb.CodeGeneratorResponse {
	r := &pluginpb.CodeGeneratorResponse{}
	for _, name := range names {
		r.File = append(r.File, &pluginpb.CodeGeneratorResponse_File{
			Name:    proto.String(name),
			Content: proto.String("package pb\n"),
		})
	}
	return r
}

func TestAddFilesAcceptsPackageFiles(t *testing.T) {
	files := map[string]string{}
	if err := addFiles(files, response("internal/pb/api.pb.go", "internal/pb/api_grpc.pb.go")); err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 || files["api.pb.go"] != "package pb\n" || files["api_grpc.pb.go"] != "package pb\n" {
		t.Errorf("files = %q", files)
	}
}

func TestAddFilesRefusesOtherPaths(t *testing.T) {
	for _, name := range []string{
		"",
		"api.pb.go",
		"main.go",
		"internal/api.pb.go",
		"internal/pbx/api.pb.go",
		"internal/pb/sub/api.pb.go",
		"internal/pb/../api.pb.go",
		"../internal/pb/api.pb.go",
		"/internal/pb/api.pb.go",
		"C:/internal/pb/api.pb.go",
		`internal\pb\api.pb.go`,
		`internal/pb/..\..\api.pb.go`,
		"internal/pb/api.pb.go:stream",
		"internal/pb/api.pb.go\n",
		"internal/pb/pb_test.go",
	} {
		files := map[string]string{}
		if err := addFiles(files, response(name)); err == nil {
			t.Errorf("%q was accepted", name)
		}
		if len(files) != 0 {
			t.Errorf("%q left %q", name, files)
		}
	}
}

func TestAddFilesRefusesBadResponses(t *testing.T) {
	failed := response("internal/pb/api.pb.go")
	failed.Error = proto.String("no go_package")
	if err := addFiles(map[string]string{}, failed); err == nil || !strings.Contains(err.Error(), "no go_package") {
		t.Errorf("error field: got %v", err)
	}
	if err := addFiles(map[string]string{}, response()); err == nil {
		t.Error("a response without files was accepted")
	}
	if err := addFiles(map[string]string{}, response("internal/pb/api.pb.go", "internal/pb/api.pb.go")); err == nil {
		t.Error("the same file twice was accepted")
	}
}

func hideStandardError(t *testing.T) {
	t.Helper()
	nowhere, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	shown := os.Stderr
	os.Stderr = nowhere
	t.Cleanup(func() {
		os.Stderr = shown
		nowhere.Close()
	})
}

func TestRunGeneratorReportsExitCode(t *testing.T) {
	hideStandardError(t)
	response, err := runGenerator(t.Context(), "./no-such-generator", &pluginpb.CodeGeneratorRequest{})
	if err == nil {
		t.Errorf("no error, response %v", response)
	}
}

func emptyWorkingFolder(t *testing.T) string {
	t.Helper()
	t.Chdir(t.TempDir())
	return "."
}

func TestReplaceFiles(t *testing.T) {
	dir := emptyWorkingFolder(t)
	write(t, filepath.Join(dir, "a.pb.go"), "old a")
	if err := replaceFiles(dir, map[string]string{"a.pb.go": "new a", "b.pb.go": "new b"}); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"a.pb.go": "new a", "b.pb.go": "new b"} {
		if got := read(t, filepath.Join(dir, name)); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	wantEntries(t, dir, 2)
}

func TestReplaceFilesStaysOnTheDiskOfTheFolder(t *testing.T) {
	dir := emptyWorkingFolder(t)
	missing := filepath.Join(dir, "missing")
	t.Setenv("TMP", missing)
	t.Setenv("TMPDIR", missing)
	if replaceFiles(dir, map[string]string{"a.pb.go": "new a"}) != nil {
		t.Error("the system's folder for temporary files was used")
	}
}

func TestReplaceFilesRemovesFilesNoLongerGenerated(t *testing.T) {
	dir := emptyWorkingFolder(t)
	write(t, filepath.Join(dir, "a.pb.go"), "old a")
	write(t, filepath.Join(dir, "gone.pb.go"), "old gone")
	write(t, filepath.Join(dir, "doc.go"), "by hand")
	write(t, filepath.Join(dir, "pb_test.go"), "by hand")
	if err := replaceFiles(dir, map[string]string{"a.pb.go": "new a"}); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"a.pb.go": "new a", "doc.go": "by hand", "pb_test.go": "by hand"} {
		if got := read(t, filepath.Join(dir, name)); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	wantEntries(t, dir, 3)
}

func TestReplaceFilesUndoesEverythingOnFailure(t *testing.T) {
	dir := emptyWorkingFolder(t)
	replaced, removed := filepath.Join(dir, "a.pb.go"), filepath.Join(dir, "gone.pb.go")
	write(t, replaced, "old a")
	write(t, removed, "old gone")
	before := []os.FileInfo{stat(t, replaced), stat(t, removed)}
	// A folder in the place of the last file makes that one fail, after a and
	// b were written and gone was removed.
	if err := os.Mkdir(filepath.Join(dir, "z.pb.go"), 0o755); err != nil {
		t.Fatal(err)
	}
	err := replaceFiles(dir, map[string]string{"a.pb.go": "new a", "b.pb.go": "new b", "z.pb.go": "new z"})
	if err == nil {
		t.Fatal("no error")
	}
	if got := read(t, replaced); got != "old a" {
		t.Errorf("a.pb.go = %q, want the old file", got)
	}
	if got := read(t, removed); got != "old gone" {
		t.Errorf("gone.pb.go = %q, want the old file", got)
	}
	// The old files themselves are back, not copies written over the new ones.
	for i, path := range []string{replaced, removed} {
		if !os.SameFile(before[i], stat(t, path)) {
			t.Errorf("%s is another file than before", filepath.Base(path))
		}
	}
	wantEntries(t, dir, 3)
}

func stat(t *testing.T, path string) os.FileInfo {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	// On Windows the identity is read only when first compared: do it now.
	os.SameFile(info, info)
	return info
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func wantEntries(t *testing.T, dir string, want int) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != want {
		t.Errorf("the folder holds %v, want %d entries", entries, want)
	}
}
