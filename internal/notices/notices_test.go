package notices

import (
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

const repoRoot = "../.."

func TestNoticesComplete(t *testing.T) {
	rerunWhenGoModChanges(t)
	headings := strings.Split(read(t, "THIRD-PARTY-NOTICES.txt"), "\n")
	modules := goCommand(t, "list", "-deps", "-f",
		"{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}}{{end}}{{end}}", "./cmd/sc-plugin")
	want := append(modules, "Go "+goCommand(t, "env", "GOVERSION")[0])
	if len(modules) == 0 {
		t.Fatal("no module found in the program")
	}
	slices.Sort(want)
	for _, name := range slices.Compact(want) {
		if !slices.Contains(headings, "## "+name) {
			t.Errorf("THIRD-PARTY-NOTICES.txt has no heading %q", "## "+name)
		}
	}
}

func rerunWhenGoModChanges(t *testing.T) { read(t, "go.mod") }

func read(t *testing.T, name string) string {
	t.Helper()
	text, err := os.ReadFile(repoRoot + "/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(text), "\r\n", "\n")
}

func goCommand(t *testing.T, args ...string) []string {
	t.Helper()
	command := exec.Command("go", args...)
	command.Dir = repoRoot
	command.Env = append(os.Environ(), "GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0")
	out, err := command.Output()
	if err != nil {
		t.Fatalf("go %s: %v", args[0], err)
	}
	var lines []string
	for line := range strings.Lines(string(out)) {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}
