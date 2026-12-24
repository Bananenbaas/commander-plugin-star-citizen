package main

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc/grpclog"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/frametest"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/passphrase"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/telemetry/telemetrytest"
)

const (
	childVariable = "SC_PLUGIN_CHILD"
	gameVariable  = "SC_PLUGIN_GAME"
	librariesTalk = "libraries talk"

	commanderKillsAfter = 2 * time.Second
	clockStep           = 16 * time.Millisecond
)

func TestMain(m *testing.M) {
	if os.Getenv(childVariable) == "1" {
		if len(os.Args) > 1 && os.Args[1] == librariesTalk {
			letLibrariesTalk()
		} else {
			playPlugin(os.Getenv(gameVariable))
		}
		return
	}
	os.Exit(m.Run())
}

func letLibrariesTalk() {
	silenceLibraries()
	log.Print("standard")
	grpclog.Info("info")
	grpclog.Warning("warning")
	grpclog.Error("error")
}

func childCommand(t *testing.T, gameAddr string, arguments ...string) *exec.Cmd {
	t.Helper()
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(program, arguments...)
	cmd.Dir = folderWithPassphrase(t, "secret")
	cmd.Env = append(os.Environ(), childVariable+"=1", gameVariable+"="+gameAddr, "GORACE=atexit_sleep_ms=0")
	return cmd
}

func folderWithPassphrase(t *testing.T, secret string) string {
	t.Helper()
	folder := t.TempDir()
	data := filepath.Join(folder, "data")
	if err := os.Mkdir(data, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(data, "passphrase.txt"), []byte(secret), 0o600); err != nil {
		t.Fatal(err)
	}
	return folder
}

func playPlugin(gameAddr string) {
	silenceLibraries()
	gameIsOff := func() passphrase.Game { return passphrase.Game{} }
	d := shipped(&passphraseSearch{pluginDir: ".", runningGame: gameIsOff})
	d.dial = func(ctx context.Context) (net.Conn, error) {
		return new(net.Dialer).DialContext(ctx, "tcp", gameAddr)
	}
	if run(context.Background(), os.Stdin, os.Stdout, d) != nil {
		os.Exit(1)
	}
}

type child struct {
	t      *testing.T
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout io.ReadCloser
	stderr bytes.Buffer
}

func startChild(t *testing.T, cmd *exec.Cmd) *child {
	t.Helper()
	c := &child{t: t, cmd: cmd}
	var err error
	if c.stdin, err = cmd.StdinPipe(); err != nil {
		t.Fatal(err)
	}
	if cmd.Stdout == nil {
		if c.stdout, err = cmd.StdoutPipe(); err != nil {
			t.Fatal(err)
		}
	}
	cmd.Stderr = &c.stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cmd.Process.Kill() })
	return c
}

func (c *child) endsAfterInputIsClosed() (took time.Duration) {
	c.t.Helper()
	closed := time.Now()
	c.stdin.Close()
	kill := time.AfterFunc(20*time.Second, func() { c.cmd.Process.Kill() })
	defer kill.Stop()
	if err := c.cmd.Wait(); err != nil {
		c.t.Errorf("ended with %v, want exit code 0", err)
	}
	took = time.Since(closed)
	if took > commanderKillsAfter {
		c.t.Errorf("ended after %v", took)
	}
	if c.stderr.Len() != 0 {
		c.t.Errorf("standard error: %q", c.stderr.String())
	}
	return took
}

func TestProcessEnds(t *testing.T) {
	for _, outputIsRead := range []bool{true, false} {
		name := map[bool]string{true: "streaming", false: "output never read"}[outputIsRead]
		t.Run(name, func(t *testing.T) {
			game := telemetrytest.New()
			game.Accept("secret")
			game.Actions(manyActions(2000)...)
			addr := telemetrytest.Listen(t, game)
			c := startChild(t, childCommand(t, addr))
			if _, err := io.WriteString(c.stdin, commanderHello+"\n"); err != nil {
				t.Fatal(err)
			}
			if outputIsRead {
				waitForLine(t, c.stdout, `"connected to the game`)
				waitForStream(t, game)
				game.Send(frametest.Pilot())
				waitForLine(t, c.stdout, `{"value":{"id":"ship","text":"Prospector"}}`)
				go io.Copy(io.Discard, c.stdout)
			} else {
				waitForStream(t, game)
				sendManyChanges(game)
			}
			took := c.endsAfterInputIsClosed()
			if !outputIsRead && took < endLimit-clockStep {
				t.Errorf("ended after %v, so the output was not blocked", took)
			}
		})
	}
}

func manyActions(n int) []string {
	var names []string
	for range n {
		names = append(names, "v_"+strings.Repeat("x", 60))
	}
	return names
}

func waitForStream(t testing.TB, game *telemetrytest.Fake) {
	t.Helper()
	opensStream := func(c telemetrytest.Call) bool { return c.Method == telemetrytest.Stream }
	deadline := time.Now().Add(20 * time.Second)
	for !slices.ContainsFunc(game.Calls(), opensStream) {
		if time.Now().After(deadline) {
			t.Fatal("the plugin did not open the stream")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func sendManyChanges(game *telemetrytest.Fake) {
	for i := range 4000 {
		f := frametest.Pilot()
		if i%2 == 0 {
			f = frametest.Menu()
		}
		game.Send(frametest.Seq(f, uint64(i+1)))
	}
}

func waitForLine(t *testing.T, from io.Reader, want string) {
	t.Helper()
	found := make(chan bool, 1)
	go func() {
		for reader := bufio.NewReaderSize(from, 16); ; {
			text, err := reader.ReadString('\n')
			if strings.Contains(text, want) || err != nil {
				found <- err == nil
				return
			}
		}
	}()
	select {
	case ok := <-found:
		if !ok {
			t.Fatalf("the output ended before %s", want)
		}
	case <-time.After(20 * time.Second):
		t.Fatalf("no %s", want)
	}
}

func TestShippedProgramEndsWithoutHello(t *testing.T) {
	program := filepath.Join(t.TempDir(), "sc-plugin.exe")
	if out, err := exec.Command("go", "build", "-o", program, ".").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	cmd := exec.Command(program)
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	startChild(t, cmd).endsAfterInputIsClosed()
	if stdout.Len() != 0 {
		t.Errorf("standard output: %q", stdout.String())
	}
}

func TestLibrariesAreSilent(t *testing.T) {
	startChild(t, childCommand(t, "", librariesTalk)).endsAfterInputIsClosed()
}
