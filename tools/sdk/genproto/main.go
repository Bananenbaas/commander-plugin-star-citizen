// Command genproto writes the plugin's internal/pb from CIG's schemas in
// proto. It needs no protoc: protocompile reads the schemas, and the two
// standard Go generators run through "go run" at a fixed version.
//
// From the root of the repo:
//
//	go -C tools/sdk run ./genproto -root ../..
//
// When it reports an error, the files in internal/pb are as they were.
package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/bufbuild/protocompile"
	"github.com/bufbuild/protocompile/protoutil"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/pluginpb"
)

const (
	module     = "github.com/Bananenbaas/commander-plugin-star-citizen"
	outputPath = "internal/pb"
)

// schemas are the files to generate from, each after the ones it imports.
var schemas = []string{
	"sc/game/telemetry/v1/types.proto",
	"sc/game/telemetry/v1/api.proto",
}

var generators = []string{
	"google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.12",
	"google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.6.0",
}

// outputName matches the only files a generator may write.
var outputName = regexp.MustCompile(`^` + outputPath + `/([a-z0-9_]+\.pb\.go)$`)

func main() {
	root := flag.String("root", ".", "root folder of the plugin's repo")
	flag.Parse()
	if err := generate(context.Background(), *root); err != nil {
		fmt.Fprintln(os.Stderr, "genproto:", err)
		os.Exit(1)
	}
}

func generate(ctx context.Context, root string) error {
	request, err := newRequest(ctx, filepath.Join(root, "proto"))
	if err != nil {
		return err
	}
	files := map[string]string{}
	for _, generator := range generators {
		response, err := runGenerator(ctx, generator, request)
		if err == nil {
			err = addFiles(files, response)
		}
		if err != nil {
			return fmt.Errorf("%s: %w", generator, err)
		}
	}
	return replaceFiles(filepath.Join(root, filepath.FromSlash(outputPath)), files)
}

// newRequest compiles the schemas into the request that protoc would send.
func newRequest(ctx context.Context, protoDir string) (*pluginpb.CodeGeneratorRequest, error) {
	compiler := protocompile.Compiler{
		Resolver:       &protocompile.SourceResolver{ImportPaths: []string{protoDir}},
		SourceInfoMode: protocompile.SourceInfoStandard,
	}
	compiled, err := compiler.Compile(ctx, schemas...)
	if err != nil {
		return nil, err
	}
	parameter := "module=" + module
	for _, schema := range schemas {
		parameter += ",M" + schema + "=" + module + "/" + outputPath
	}
	request := &pluginpb.CodeGeneratorRequest{FileToGenerate: schemas, Parameter: &parameter}
	for _, file := range compiled {
		request.ProtoFile = append(request.ProtoFile, protoutil.ProtoFromFileDescriptor(file))
	}
	return request, nil
}

// runGenerator runs one generator. A failure to build it or an exit code
// other than 0 is an error.
func runGenerator(ctx context.Context, generator string, request *pluginpb.CodeGeneratorRequest) (*pluginpb.CodeGeneratorResponse, error) {
	input, err := proto.Marshal(request)
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, "go", "run", generator)
	cmd.Stdin = bytes.NewReader(input)
	cmd.Stderr = os.Stderr
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	response := &pluginpb.CodeGeneratorResponse{}
	if err := proto.Unmarshal(output, response); err != nil {
		return nil, err
	}
	return response, nil
}

// addFiles adds the files of a response to files, by their name inside
// internal/pb. It refuses a response with an error, without files, with a file
// anywhere else, or with a file that is there already.
func addFiles(files map[string]string, response *pluginpb.CodeGeneratorResponse) error {
	if response.Error != nil {
		return fmt.Errorf("the generator reports: %s", response.GetError())
	}
	if len(response.File) == 0 {
		return errors.New("the generator returned no files")
	}
	for _, file := range response.File {
		match := outputName.FindStringSubmatch(file.GetName())
		if match == nil {
			return fmt.Errorf("refused output file %q: only %s/*.pb.go is allowed", file.GetName(), outputPath)
		}
		name := match[1]
		if _, ok := files[name]; ok {
			return fmt.Errorf("output file %q came twice", file.GetName())
		}
		files[name] = file.GetContent()
	}
	return nil
}

// replaceFiles makes files the only *.pb.go files in dir: it writes them and
// removes the ones that are no longer generated. Other files are not touched.
// When it returns an error, the files in dir are as they were, unless the
// error says that undoing failed too. A killed process can leave a mix of old
// and new files; git restores it.
func replaceFiles(dir string, files map[string]string) (err error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	names := slices.Collect(maps.Keys(files))
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".pb.go") {
			names = append(names, entry.Name())
		}
	}
	slices.Sort(names)
	names = slices.Compact(names)

	// The new files are written here first, and the old ones moved here. It is
	// inside dir so that a rename never crosses to another disk.
	temporary, err := os.MkdirTemp(dir, ".genproto-")
	if err != nil {
		return err
	}
	var undo []func() error
	defer func() {
		if err != nil {
			var failed []error
			for _, step := range slices.Backward(undo) {
				failed = append(failed, step())
			}
			if undoErr := errors.Join(failed...); undoErr != nil {
				err = fmt.Errorf("%w; undoing failed, old files are left in %s: %w", err, temporary, undoErr)
				return
			}
		}
		os.RemoveAll(temporary)
	}()

	for name, content := range files {
		if err := os.WriteFile(filepath.Join(temporary, name+".new"), []byte(content), 0o644); err != nil {
			return err
		}
	}
	for _, name := range names {
		target := filepath.Join(dir, name)
		old := filepath.Join(temporary, name+".old")
		info, err := os.Lstat(target)
		switch {
		case errors.Is(err, fs.ErrNotExist):
		case err != nil:
			return err
		case !info.Mode().IsRegular():
			return fmt.Errorf("%s is not a regular file", target)
		default:
			if err := os.Rename(target, old); err != nil {
				return err
			}
			undo = append(undo, func() error { return os.Rename(old, target) })
		}
		if _, ok := files[name]; ok {
			if err := os.Rename(filepath.Join(temporary, name+".new"), target); err != nil {
				return err
			}
			undo = append(undo, func() error { return os.Remove(target) })
		}
	}
	return nil
}
