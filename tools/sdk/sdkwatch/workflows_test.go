package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func workflow(t *testing.T, name string) string {
	t.Helper()
	text, err := os.ReadFile(filepath.Join("..", "..", "..", ".github", "workflows", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

func TestGeneratedCodeIsComparedBeforeAnyCodeRuns(t *testing.T) {
	ci := workflow(t, "ci.yml")
	compared := strings.Index(ci, "git diff --cached --exit-code -- internal/pb")
	if compared < 0 {
		t.Fatal("the generated code is not compared")
	}
	for _, runsCode := range []string{"go vet", "go test", "go build", "sdk test", "sdk vet"} {
		if first := strings.Index(ci, runsCode); first >= 0 && first < compared {
			t.Errorf("%q comes before the comparison", runsCode)
		}
	}
}

func TestNoWorkflowCachesGo(t *testing.T) {
	for _, name := range []string{"ci.yml", "sdk-watch.yml", "release.yml"} {
		text := workflow(t, name)
		if setups, uncached := strings.Count(text, "uses: actions/setup-go@"), strings.Count(text, "cache: false"); setups != uncached {
			t.Errorf("%s: %d of %d Go setups without a cache", name, uncached, setups)
		}
	}
}
