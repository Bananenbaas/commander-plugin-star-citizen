package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/pluginpb"
)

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

func TestRunGeneratorReportsExitCode(t *testing.T) {
	response, err := runGenerator(t.Context(), "./no-such-generator", &pluginpb.CodeGeneratorRequest{})
	if err == nil {
		t.Errorf("no error, response %v", response)
	}
}

func TestReplaceFiles(t *testing.T) {
	dir := t.TempDir()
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

func TestReplaceFilesKeepsOldFilesOnFailure(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a.pb.go"), "old a")
	// A folder in the place of the last file makes that one fail, after a and b.
	if err := os.Mkdir(filepath.Join(dir, "c.pb.go"), 0o755); err != nil {
		t.Fatal(err)
	}
	err := replaceFiles(dir, map[string]string{"a.pb.go": "new a", "b.pb.go": "new b", "c.pb.go": "new c"})
	if err == nil {
		t.Fatal("no error")
	}
	if got := read(t, filepath.Join(dir, "a.pb.go")); got != "old a" {
		t.Errorf("a.pb.go = %q, want the old file", got)
	}
	wantEntries(t, dir, 2)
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
