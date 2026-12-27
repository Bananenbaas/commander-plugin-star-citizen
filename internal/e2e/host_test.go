package e2e

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Bananenbaas/commander-plugins/protocol"
)

const (
	hostVariable  = "SC_PLUGHOST"
	childVariable = "SC_PLUGIN_CHILD"
	gameVariable  = "SC_PLUGIN_GAME"

	repoRoot   = "../.."
	markerFile = "plughost-test"
	pluginID   = "star-citizen"
	patience   = 20 * time.Second
)

type event struct {
	AtMs    int64 `json:"at_ms"`
	Log     string
	Changed bool
	Failed  string
	Answer  *answer
}

type answer struct {
	To      string
	Error   string
	Plugin  *plugin
	Signals []string
	Values  map[string]string
}

type plugin struct {
	Name    string
	On      bool
	Asked   bool
	Status  string
	Log     string
	Values  []protocol.Entry
	Actions []protocol.Entry
	Signals []protocol.Entry
}

type commander struct {
	t          *testing.T
	folder     string
	stdin      io.WriteCloser
	answers    chan answer
	canConfirm bool
	ended      chan struct{}

	mu     sync.Mutex
	events []event
}

func hostProgram(t *testing.T) string {
	t.Helper()
	program := os.Getenv(hostVariable)
	if program == "" {
		t.Skip(hostVariable + " is not set: run tools/plughost/run.ps1, which builds the test host from Commander's source")
	}
	return program
}

func newConfiguration(t *testing.T, secret string) string {
	t.Helper()
	folder := t.TempDir()
	write(t, "", folder, markerFile)
	manifest, err := os.ReadFile(filepath.Join(repoRoot, "dist-files", "plugin.toml"))
	if err != nil {
		t.Fatal(err)
	}
	symbols := os.DirFS(filepath.Join(repoRoot, "assets", "symbols"))
	if err := os.CopyFS(filepath.Join(folder, "plugins", pluginID, "symbols"), symbols); err != nil {
		t.Fatal(err)
	}
	write(t, string(manifest), folder, "plugins", pluginID, "plugin.toml")
	write(t, secret, folder, "plugins", pluginID, "data", "passphrase.txt")
	return folder
}

func write(t *testing.T, text string, path ...string) {
	t.Helper()
	file := filepath.Join(path...)
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func buildPlugin(t *testing.T, folder string) {
	t.Helper()
	program := filepath.Join(folder, "plugins", pluginID, "sc-plugin.exe")
	build := exec.Command("go", "test", "-c", "-o", program, "./cmd/sc-plugin")
	build.Dir = repoRoot
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}

func startCommander(t *testing.T, program, folder, gameAddr string) *commander {
	t.Helper()
	c := &commander{t: t, folder: folder, answers: make(chan answer, 1), ended: make(chan struct{})}
	cmd := exec.Command(program, "-dir", folder)
	cmd.Env = append(os.Environ(), childVariable+"=1", gameVariable+"="+gameAddr)
	cmd.Stderr = os.Stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if c.stdin, err = cmd.StdinPipe(); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	go c.read(stdout)
	t.Cleanup(func() {
		c.stdin.Close()
		kill := time.AfterFunc(patience, func() { cmd.Process.Kill() })
		defer kill.Stop()
		<-c.ended
		if err := cmd.Wait(); err != nil {
			t.Errorf("the test host ended with %v", err)
		}
	})
	return c
}

func (c *commander) read(from io.Reader) {
	defer close(c.ended)
	for lines := bufio.NewScanner(from); lines.Scan(); {
		var e event
		if err := json.Unmarshal(lines.Bytes(), &e); err != nil {
			c.t.Errorf("the test host wrote %q", lines.Text())
			continue
		}
		c.mu.Lock()
		c.events = append(c.events, e)
		c.mu.Unlock()
		if e.Answer != nil {
			c.answers <- *e.Answer
		}
	}
}

func (c *commander) seen() []event {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.events)
}

func (c *commander) logs() []string {
	var logs []string
	for _, e := range c.seen() {
		if e.Log != "" {
			logs = append(logs, strings.ReplaceAll(e.Log, c.folder, "<configuration>"))
		}
	}
	return logs
}

func (c *commander) tell(command ...string) answer {
	c.t.Helper()
	line := strings.Join(command, " ")
	if _, err := io.WriteString(c.stdin, line+"\n"); err != nil {
		c.t.Fatalf("%s: %v", line, err)
	}
	select {
	case a := <-c.answers:
		if a.To != line {
			c.t.Fatalf("answer to %q, want one to %q", a.To, line)
		}
		return a
	case <-time.After(patience):
		c.t.Fatalf("no answer to %q", line)
	}
	return answer{}
}

func (c *commander) mustDo(command ...string) {
	c.t.Helper()
	if a := c.tell(command...); a.Error != "" {
		c.t.Fatalf("%s: %s", strings.Join(command, " "), a.Error)
	}
}

func (c *commander) shows(values ...string) answer {
	c.t.Helper()
	a := c.tell(append([]string{"state", pluginID}, values...)...)
	if a.Plugin == nil {
		c.t.Fatalf("Commander does not know the plugin: %s", a.Error)
	}
	return a
}

func (c *commander) waitUntil(what string, is func(answer) bool, values ...string) answer {
	c.t.Helper()
	deadline := time.Now().Add(patience)
	for {
		a := c.shows(values...)
		if is(a) {
			return a
		}
		if time.Now().After(deadline) {
			c.t.Fatalf("not %s: status %q, signals %q, values %q, log:\n%s",
				what, a.Plugin.Status, a.Signals, a.Values, strings.Join(c.logs(), "\n"))
		}
		time.Sleep(20 * time.Millisecond)
	}
}
