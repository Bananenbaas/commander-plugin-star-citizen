package telemetry

import (
	"context"
	"fmt"
	"net"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/frametest"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/passphrase"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/telemetry/telemetrytest"
)

const (
	connectedByFile    = "connected to the game (passphrase from passphrase.txt)"
	connectedByProfile = "connected to the game (passphrase from the game's settings files)"
)

var linkNames = map[catalog.Link]string{
	catalog.LinkOffline:         "Offline",
	catalog.LinkConnected:       "Connected",
	catalog.LinkNoPassphrase:    "NoPassphrase",
	catalog.LinkWrongPassphrase: "WrongPassphrase",
	catalog.LinkStale:           "Stale",
}

type rig struct {
	t       *testing.T
	game    *telemetrytest.Fake
	options Options
	client  *Client
	start   time.Time
	running context.Context
	cancel  context.CancelFunc
	ended   chan struct{}

	inBubble   bool
	inCallback atomic.Bool
	openConns  atomic.Int32

	mu     sync.Mutex
	events []string
	dials  []string
	found  []passphrase.Candidate
	err    error

	onFrame func()
	onLink  func(catalog.Link)
}

func newRig(t *testing.T) *rig {
	t.Helper()
	r := &rig{t: t, game: telemetrytest.New(), start: time.Now(), ended: make(chan struct{})}
	r.game.Accept("secret")
	r.game.Actions("v_lights", "v_vtol_toggle")
	r.offers(fromFile("secret"))
	r.options = Options{
		Dial: r.dial(r.game.Dial),
		Candidates: func() ([]passphrase.Candidate, error) {
			defer r.callback("look", "")()
			r.mu.Lock()
			defer r.mu.Unlock()
			return r.found, r.err
		},
		Forget: func() { r.callback("forget", "")() },
		OnFrame: func(f *pb.TelemetryStreamResponse) {
			defer r.callback("frame", fmt.Sprint(f.GetHeader().GetSequence()))()
			if r.onFrame != nil {
				r.onFrame()
			}
		},
		OnLink: func(l catalog.Link) {
			defer r.callback("link", linkNames[l])()
			if r.onLink != nil {
				r.onLink(l)
			}
		},
		OnActions: func(names []string) { r.callback("actions", strings.Join(names, " "))() },
		Log:       func(line string) { r.callback("log", line)() },
		Waits:     DefaultWaits,
	}
	return r
}

func fromFile(p string) passphrase.Candidate {
	return passphrase.Candidate{Secret: passphrase.NewSecret(p), Source: passphrase.SourceFile}
}

func fromProfile(p string) passphrase.Candidate {
	return passphrase.Candidate{Secret: passphrase.NewSecret(p), Source: passphrase.SourceProfile}
}

func (r *rig) offers(found ...passphrase.Candidate) { r.answersLooksWith(found, nil) }

func (r *rig) answersLooksWith(found []passphrase.Candidate, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.found, r.err = found, err
}

func (r *rig) callback(kind, what string) (done func()) {
	if r.inCallback.Swap(true) {
		r.t.Errorf("%s %s while another callback runs", kind, what)
	}
	r.mu.Lock()
	r.events = append(r.events, strings.TrimSpace(fmt.Sprintf("%v %s %s", time.Since(r.start), kind, what)))
	r.mu.Unlock()
	return func() { r.inCallback.Store(false) }
}

type countedConn struct {
	net.Conn
	closeOnce sync.Once
	open      *atomic.Int32
}

func (c *countedConn) Close() error {
	c.closeOnce.Do(func() { c.open.Add(-1) })
	return c.Conn.Close()
}

func (r *rig) dial(next func(context.Context) (net.Conn, error)) func(context.Context) (net.Conn, error) {
	return func(ctx context.Context) (net.Conn, error) {
		r.mu.Lock()
		r.dials = append(r.dials, time.Since(r.start).String())
		r.mu.Unlock()
		conn, err := next(ctx)
		if err != nil {
			return nil, err
		}
		if open := r.openConns.Add(1); open > 1 {
			r.t.Errorf("%d connections at once", open)
		}
		return &countedConn{Conn: conn, open: &r.openConns}, nil
	}
}

func (r *rig) run() {
	r.running, r.cancel = context.WithCancel(context.Background())
	r.client = New(r.options)
	go func() {
		defer close(r.ended)
		r.client.Run(r.running)
	}()
	r.t.Cleanup(r.finish)
}

func (r *rig) finish() {
	r.cancel()
	<-r.ended
	if r.inBubble {
		synctest.Wait()
	}
	if open := r.openConns.Load(); open != 0 {
		r.t.Errorf("%d connections still open after Run", open)
	}
	r.game.Close()
}

func (r *rig) at(since time.Duration) {
	r.t.Helper()
	wait := since - time.Since(r.start)
	if wait < 0 {
		r.t.Fatalf("%v is in the past", since)
	}
	time.Sleep(wait)
	synctest.Wait()
}

func (r *rig) of(kinds ...string) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var found []string
	for _, e := range r.events {
		parts := strings.SplitN(e, " ", 3)
		if !slices.Contains(kinds, parts[1]) {
			continue
		}
		if len(kinds) == 1 {
			parts = slices.Delete(parts, 1, 2)
		}
		found = append(found, strings.Join(parts, " "))
	}
	return found
}

func (r *rig) wants(kind string, want ...string) {
	r.t.Helper()
	r.same(kind, r.of(kind), want)
}

func (r *rig) wantsCalls(method string, want ...string) {
	r.t.Helper()
	r.same(method, r.calls(method), want)
}

func (r *rig) calls(method string) []string {
	var found []string
	for _, c := range r.game.Calls() {
		if c.Method == method {
			found = append(found, fmt.Sprintf("%v %s", c.At.Sub(r.start), c.Passphrase))
		}
	}
	return found
}

func (r *rig) dialTimes() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.dials)
}

func (r *rig) same(what string, got, want []string) {
	r.t.Helper()
	if !slices.Equal(got, want) {
		r.t.Errorf("%s:\n got  %q\n want %q", what, got, want)
	}
}

func inBubble(t *testing.T, test func(t *testing.T, r *rig)) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		r := newRig(t)
		r.inBubble = true
		test(t, r)
	})
}

func flying(sequence uint64) *pb.TelemetryStreamResponse {
	return frametest.Seq(frametest.Pilot(), sequence)
}

func inMenu(sequence uint64) *pb.TelemetryStreamResponse {
	return frametest.Seq(frametest.Menu(), sequence)
}
