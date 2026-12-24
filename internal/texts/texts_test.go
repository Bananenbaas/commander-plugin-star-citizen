package texts

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestEveryWordOfTheCodeIsInTheFile(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "words.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var inCode []Word
	ast.Inspect(file, func(node ast.Node) bool {
		if literal, ok := node.(*ast.BasicLit); ok {
			id, err := strconv.Unquote(literal.Value)
			if err != nil {
				t.Fatal(err)
			}
			inCode = append(inCode, Word(id))
		}
		return true
	})
	slices.Sort(inCode)
	if inFile := slices.Sorted(maps.Keys(English().Words)); !slices.Equal(inCode, inFile) {
		t.Errorf("words in the code:\n%q\nin the file:\n%q", inCode, inFile)
	}
}

func TestNoTextIsEmpty(t *testing.T) {
	var file any
	if err := json.Unmarshal(english, &file); err != nil {
		t.Fatal(err)
	}
	var look func(path string, node any)
	look = func(path string, node any) {
		switch node := node.(type) {
		case map[string]any:
			for key, inside := range node {
				look(path+"/"+key, inside)
			}
		case string:
			if node == "" || node != strings.TrimSpace(node) {
				t.Errorf("%s is %q", path, node)
			}
		}
	}
	look("", file)
}

func TestNoIDComesTwice(t *testing.T) {
	decoder := json.NewDecoder(bytes.NewReader(english))
	var look func(path string)
	look = func(path string) {
		token, err := decoder.Token()
		if err != nil {
			t.Fatal(err)
		}
		if token != json.Delim('{') {
			return
		}
		seen := map[string]bool{}
		for decoder.More() {
			key, err := decoder.Token()
			if err != nil {
				t.Fatal(err)
			}
			id := key.(string)
			if seen[id] {
				t.Errorf("%s/%s comes twice", path, id)
			}
			seen[id] = true
			look(path + "/" + id)
		}
		if _, err := decoder.Token(); err != nil {
			t.Fatal(err)
		}
	}
	look("")
	if _, err := decoder.Token(); err != io.EOF {
		t.Errorf("after the texts: %v", err)
	}
}

func TestAFieldThatTheCodeDoesNotKnowIsRefused(t *testing.T) {
	if _, err := parse([]byte(`{"values":{"speed":{"name":"Speed","exmaple":"1 m/s"}}}`)); err == nil {
		t.Error("a misspelled field was taken")
	}
}
