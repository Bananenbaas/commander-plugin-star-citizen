package texts

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestEveryWordOfTheCodeIsInTheFile(t *testing.T) {
	inCode := append(constantsIn(t, "words.go"), constantsIn(t, "patterns.go")...)
	slices.Sort(inCode)
	if inFile := slices.Sorted(maps.Keys(English().Words)); !slices.Equal(inCode, inFile) {
		t.Errorf("words in the code:\n%q\nin the file:\n%q", inCode, inFile)
	}
}

func constantsIn(t *testing.T, path string) []Word {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var constants []Word
	ast.Inspect(file, func(node ast.Node) bool {
		constant, ok := node.(*ast.ValueSpec)
		if !ok {
			return true
		}
		for _, value := range constant.Values {
			if literal, ok := value.(*ast.BasicLit); ok {
				id, err := strconv.Unquote(literal.Value)
				if err != nil {
					t.Fatal(err)
				}
				constants = append(constants, Word(id))
			}
		}
		return true
	})
	return constants
}

func TestEveryPatternHoldsExactlyItsPlaceholders(t *testing.T) {
	inBraces := regexp.MustCompile(`\{[^}]*\}?|\}`)
	for id, text := range English().Words {
		got, want := inBraces.FindAllString(text, -1), slices.Clone(placeholders[id])
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%s is %q, want each of %q once", id, text, want)
		}
	}
	for _, id := range constantsIn(t, "patterns.go") {
		if len(placeholders[id]) == 0 {
			t.Errorf("the pattern %s has no placeholders", id)
		}
	}
}

func TestFilledInTextIsNotFilledInAgain(t *testing.T) {
	language := &Texts{Words: map[Word]string{DateAndTime: "{month} {day}, {year} {time}"}}
	if got := language.Fill(DateAndTime, "24", "{year}", "2956", "14:05"); got != "{year} 24, 2956 14:05" {
		t.Errorf("got %q", got)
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
		case []any:
			for i, inside := range node {
				look(path+"/"+strconv.Itoa(i), inside)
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
		if token == json.Delim('[') {
			for decoder.More() {
				look(path)
			}
			if _, err := decoder.Token(); err != nil {
				t.Fatal(err)
			}
			return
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
