package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	gotypes "go/types"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const (
	pluginModule = "github.com/Bananenbaas/commander-plugin-star-citizen"
	schemaTypes  = pluginModule + "/internal/pb"
)

func TestUsedFieldsExist(t *testing.T) {
	present, err := loadRepo(repoRoot)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := readUsed("used.txt", present.items); err != nil {
		t.Error(err)
	}
}

func TestUsedFieldsAreTheOnesInTheProgram(t *testing.T) {
	listed := strings.Fields(read(t, "used.txt"))
	if !slices.IsSorted(listed) {
		t.Error("used.txt is not sorted")
	}
	inProgram := fieldsInProgram(t)
	for _, name := range inProgram {
		if !slices.Contains(listed, name) {
			t.Errorf("used.txt misses %s", name)
		}
	}
	for _, name := range listed {
		if !slices.Contains(inProgram, name) {
			t.Errorf("used.txt holds %s, which the program does not use", name)
		}
	}
}

type goPackage struct {
	ImportPath string
	Dir        string
	Export     string
	GoFiles    []string
	Module     *struct{ Path string }
}

func fieldsInProgram(t *testing.T) []string {
	t.Helper()
	packages := listPackages(t)
	exports := map[string]string{}
	for _, p := range packages {
		exports[p.ImportPath] = p.Export
	}
	files := token.NewFileSet()
	imports := importer.ForCompiler(files, "gc", func(path string) (io.ReadCloser, error) {
		return os.Open(exports[path])
	})
	fields := map[string]bool{}
	messages := messageNames(t)
	for _, p := range packages {
		if p.Module == nil || p.Module.Path != pluginModule || p.ImportPath == schemaTypes {
			continue
		}
		parsed := parsePackage(t, files, p)
		info := &gotypes.Info{
			Selections: map[*ast.SelectorExpr]*gotypes.Selection{},
			Types:      map[ast.Expr]gotypes.TypeAndValue{},
		}
		config := gotypes.Config{Importer: imports}
		if _, err := config.Check(p.ImportPath, files, parsed, info); err != nil {
			t.Fatal(err)
		}
		for _, file := range parsed {
			ast.Inspect(file, func(node ast.Node) bool {
				message, members := membersIn(info, node)
				for _, member := range members {
					if field, ok := protoField(message, member); ok {
						fields[messages[message.Obj().Name()]+"."+field] = true
					}
				}
				return true
			})
		}
	}
	return slices.Sorted(maps.Keys(fields))
}

func listPackages(t *testing.T) []goPackage {
	t.Helper()
	command := exec.Command("go", "list", "-export", "-deps", "-json=ImportPath,Dir,Export,GoFiles,Module", "./cmd/sc-plugin")
	command.Dir = repoRoot
	var problems bytes.Buffer
	command.Stderr = &problems
	output, err := command.Output()
	if err != nil {
		t.Fatalf("the plugin does not build: %v\n%s", err, &problems)
	}
	var packages []goPackage
	for decoder := json.NewDecoder(bytes.NewReader(output)); ; {
		var p goPackage
		err := decoder.Decode(&p)
		if errors.Is(err, io.EOF) {
			return packages
		}
		if err != nil {
			t.Fatal(err)
		}
		packages = append(packages, p)
	}
}

func parsePackage(t *testing.T, files *token.FileSet, p goPackage) []*ast.File {
	t.Helper()
	var parsed []*ast.File
	for _, name := range p.GoFiles {
		file, err := parser.ParseFile(files, filepath.Join(p.Dir, name), nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		parsed = append(parsed, file)
	}
	return parsed
}

func membersIn(info *gotypes.Info, node ast.Node) (*gotypes.Named, []string) {
	switch node := node.(type) {
	case *ast.SelectorExpr:
		if selection := info.Selections[node]; selection != nil {
			return messageType(selection.Recv()), []string{strings.TrimPrefix(node.Sel.Name, "Get")}
		}
	case *ast.CompositeLit:
		var members []string
		for _, element := range node.Elts {
			if pair, ok := element.(*ast.KeyValueExpr); ok {
				if key, ok := pair.Key.(*ast.Ident); ok {
					members = append(members, key.Name)
				}
			}
		}
		return messageType(info.TypeOf(node)), members
	}
	return nil, nil
}

func messageType(t gotypes.Type) *gotypes.Named {
	if pointer, ok := gotypes.Unalias(t).(*gotypes.Pointer); ok {
		t = pointer.Elem()
	}
	named, ok := gotypes.Unalias(t).(*gotypes.Named)
	if !ok || named.Obj().Pkg() == nil || named.Obj().Pkg().Path() != schemaTypes {
		return nil
	}
	return named
}

func protoField(message *gotypes.Named, member string) (string, bool) {
	if message == nil {
		return "", false
	}
	fields, ok := message.Underlying().(*gotypes.Struct)
	if !ok {
		return "", false
	}
	for i := range fields.NumFields() {
		if fields.Field(i).Name() != member {
			continue
		}
		for part := range strings.SplitSeq(reflect.StructTag(fields.Tag(i)).Get("protobuf"), ",") {
			if name, ok := strings.CutPrefix(part, "name="); ok {
				return name, true
			}
		}
	}
	return "", false
}

func messageNames(t *testing.T) map[string]string {
	t.Helper()
	present, err := loadRepo(repoRoot)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]string{}
	for name, item := range present.items {
		if item.kind == kindMessage {
			names[strings.ReplaceAll(name, ".", "_")] = name
		}
	}
	return names
}
