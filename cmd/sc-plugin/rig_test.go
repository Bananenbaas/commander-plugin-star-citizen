package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/frametest"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/passphrase"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/telemetry"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/telemetry/telemetrytest"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/texts"
)

const commanderHello = `{"hello":{"commander":"0.3.0","protocol":1}}`

type line struct {
	at     time.Duration
	kind   string
	id     string
	state  string
	color  string
	symbol string
	raw    string
}

type rig struct {
	t      testing.TB
	game   *telemetrytest.Fake
	deps   deps
	start  time.Time
	ended  chan error
	onLine func(line)

	inRead   *io.PipeReader
	in       *io.PipeWriter
	out      *io.PipeReader
	outWrite *io.PipeWriter

	mu         sync.Mutex
	lines      []line
	features   []string
	candidates []passphrase.Candidate
	lookErr    error
	sequence   uint64
}

func newRig(t testing.TB) *rig {
	r := &rig{t: t, game: telemetrytest.New(), start: time.Now(), ended: make(chan error, 1)}
	r.inRead, r.in = io.Pipe()
	r.out, r.outWrite = io.Pipe()
	r.game.Accept("secret")
	r.game.Actions(ourGameActions()...)
	r.offers("secret")
	r.onLine = r.keep
	r.deps = deps{
		candidates: func() ([]passphrase.Candidate, error) {
			r.mu.Lock()
			defer r.mu.Unlock()
			return r.candidates, r.lookErr
		},
		forget:      func() {},
		fileIgnored: func() bool { return false },
		dial:        r.game.Dial,
		waits:       telemetry.DefaultWaits,
		texts:       texts.English(),
	}
	return r
}

func ourGameActions() []string {
	var names []string
	for _, a := range catalog.Actions {
		names = append(names, a.Game)
	}
	return names
}

func (r *rig) offers(passphrases ...string) {
	var found []passphrase.Candidate
	for _, p := range passphrases {
		found = append(found, passphrase.Candidate{Secret: passphrase.NewSecret(p), Source: passphrase.SourceProfile})
	}
	r.answersLooksWith(found, nil)
}

func (r *rig) answersLooksWith(found []passphrase.Candidate, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.candidates, r.lookErr = found, err
}

func inBubble(t *testing.T, test func(t *testing.T, r *rig)) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		r := newRig(t)
		test(t, r)
		r.finish()
	})
}

func connected(t *testing.T, test func(t *testing.T, r *rig)) {
	t.Helper()
	inBubble(t, func(t *testing.T, r *rig) {
		r.run()
		r.hello()
		r.at(time.Second)
		test(t, r)
	})
}

func (r *rig) runOnly() {
	go func() { r.ended <- run(context.Background(), r.inRead, r.outWrite, r.deps) }()
}

func (r *rig) run() {
	r.runOnly()
	go r.readLines()
}

func (r *rig) readLines() {
	scanner := bufio.NewScanner(r.out)
	scanner.Buffer(nil, 64<<10)
	for scanner.Scan() {
		r.onLine(parseLine(r.t, time.Since(r.start), scanner.Text()))
	}
}

func parseLine(t testing.TB, at time.Duration, raw string) line {
	var m struct {
		Hello  json.RawMessage
		Log    string
		Failed *struct{ ID, Reason string }
		Value  *struct{ ID, Text, Color, Symbol string }
		Signal *struct {
			ID string
			On bool
		}
	}
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		t.Errorf("not a JSON object: %q", raw)
	}
	l := line{at: at, raw: raw}
	switch {
	case m.Hello != nil:
		l.kind = "hello"
	case m.Value != nil:
		l.kind, l.id, l.color, l.symbol = "value", m.Value.ID, m.Value.Color, m.Value.Symbol
		l.state = m.Value.Text + m.Value.Color
	case m.Signal != nil:
		l.kind, l.id, l.state = "signal", m.Signal.ID, fmt.Sprint(m.Signal.On)
	case m.Failed != nil:
		l.kind, l.id, l.state = "failed", m.Failed.ID, m.Failed.Reason
	default:
		l.kind, l.state = "log", m.Log
	}
	return l
}

func (r *rig) keep(l line) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lines = append(r.lines, l)
}

func (r *rig) finish() {
	r.t.Helper()
	select {
	case <-r.ended:
	default:
		stopped := time.Now()
		r.in.Close()
		r.wantsEnd(stopped)
	}
	r.release()
}

func (r *rig) wantsEnd(since time.Time) error {
	r.t.Helper()
	select {
	case err := <-r.ended:
		if took := time.Since(since); took > endLimit {
			r.t.Errorf("ended after %v", took)
		}
		return err
	case <-time.After(time.Minute):
		r.t.Error("did not end in a minute")
		return nil
	}
}

func (r *rig) release() {
	r.in.Close()
	r.inRead.Close()
	r.out.Close()
	r.outWrite.Close()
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

func (r *rig) writes(text string) {
	if _, err := io.WriteString(r.in, text+"\n"); err != nil {
		r.t.Error(err)
	}
}

func (r *rig) hello() {
	if r.features == nil {
		r.writes(commanderHello)
		return
	}
	r.writes(helloWith(r.features...))
}

func helloWith(features ...string) string {
	list, err := json.Marshal(features)
	if err != nil {
		panic(err)
	}
	return `{"hello":{"commander":"0.3.0","features":` + string(list) + `,"protocol":1}}`
}

func (r *rig) press(ids ...string) {
	var lines []string
	for _, id := range ids {
		lines = append(lines, fmt.Sprintf(`{"action":{"id":%q}}`, id))
	}
	r.writes(strings.Join(lines, "\n"))
}

func (r *rig) send(f *pb.TelemetryStreamResponse) {
	r.sequence++
	r.game.Send(frametest.Seq(f, r.sequence))
	synctest.Wait()
}

func (r *rig) seen() []line {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.lines)
}

func (r *rig) of(kind, id string) []string {
	var found []string
	for _, l := range r.seen() {
		if l.kind == kind && l.id == id {
			found = append(found, fmt.Sprintf("%v %s", l.at, l.state))
		}
	}
	return found
}

func (r *rig) logs() []string {
	var found []string
	for _, l := range r.seen() {
		if l.kind == "log" && !strings.HasPrefix(l.state, "game actions") {
			found = append(found, fmt.Sprintf("%v %s", l.at, l.state))
		}
	}
	return found
}

func (r *rig) wants(kind, id string, want ...string) {
	r.t.Helper()
	r.same(kind+" "+id, r.of(kind, id), want)
}

func (r *rig) wantsLogsAfterConnecting(want ...string) {
	r.t.Helper()
	first := []string{"0s SC Link dev", "0s connected to the game (passphrase from the game's settings files)"}
	r.same("log", r.logs(), append(first, want...))
}

func (r *rig) wantsTriggered(want ...string) {
	r.t.Helper()
	r.same("triggered", r.game.Triggered(), want)
}

func (r *rig) same(what string, got, want []string) {
	r.t.Helper()
	if !slices.Equal(got, want) {
		r.t.Errorf("%s:\n got  %q\n want %q", what, got, want)
	}
}

func withGear(f *pb.TelemetryStreamResponse, state pb.VehicleComponentDeploymentState) *pb.TelemetryStreamResponse {
	f.Vehicle.State.Flight.State.Gear = state.Enum()
	return f
}

func gearUp() *pb.TelemetryStreamResponse {
	return withGear(frametest.Pilot(), pb.VehicleComponentDeploymentState_VEHICLE_COMPONENT_DEPLOYMENT_STATE_RETRACTED)
}
