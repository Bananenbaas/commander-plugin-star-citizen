package main

import (
	"bytes"
	"context"
	"errors"
	"net"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"google.golang.org/grpc/test/bufconn"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/frametest"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/passphrase"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/telemetry"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/telemetry/telemetrytest"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/texts"
)

func gameIsOff() bool { return false }

func builtIn(t *testing.T) []telemetrytest.Moment {
	t.Helper()
	session, err := openSession("")
	if err != nil {
		t.Fatal(err)
	}
	return session
}

func TestBuiltInSessionShowsWhatThePluginCanDo(t *testing.T) {
	board := catalog.New(texts.English())
	first := make(map[string]time.Duration)
	shown := make(map[string]bool)
	var gearWentOff bool
	see := func(at time.Duration, change catalog.Change) {
		for _, v := range slices.Concat(change.Values, change.SlowValues) {
			shown[v.ID] = shown[v.ID] || v.Text != ""
		}
		for _, s := range change.Signals {
			if _, seen := first[s.ID]; s.On && !seen {
				first[s.ID] = at
			}
			gearWentOff = gearWentOff || s.ID == "gear" && !s.On && first["gear"] > 0
		}
	}
	start := time.Now()
	board.Link(catalog.LinkConnected, start)
	session := builtIn(t)
	for i, m := range session {
		see(m.At, board.Frame(m.Frame, start.Add(m.At)))
		if i+1 < len(session) {
			next := session[i+1].At
			see(next, board.Tick(start.Add(next-time.Millisecond)))
		}
	}
	for _, id := range []string{
		"in_game", "on_foot", "pilot", "mining", "gear", "shields", "lights", "quantum",
		"quantum_ready", "landed", "scm", "nav", "warning", "low_fuel", "armistice",
	} {
		if _, seen := first[id]; !seen {
			t.Errorf("signal %s never goes on", id)
		}
	}
	thirdWeaponAndUp := regexp.MustCompile(`^weapon_[3-8]_`)
	for _, v := range board.Hello(nil).Values {
		if !shown[v.ID] && !thirdWeaponAndUp.MatchString(v.ID) {
			t.Errorf("value %s never shows anything", v.ID)
		}
	}
	if !gearWentOff {
		t.Error("the gear never goes up")
	}
	if first["in_game"] > 10*time.Second {
		t.Errorf("in the game only after %v", first["in_game"])
	}
	if length := session[len(session)-1].At; length < 45*time.Second || length > 90*time.Second {
		t.Errorf("the session takes %v", length)
	}
}

type lockedBuffer struct {
	mu   sync.Mutex
	text bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.text.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.text.String()
}

type pipePort struct {
	mu       sync.Mutex
	listener *bufconn.Listener
}

func (p *pipePort) listen(string) (net.Listener, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.listener = bufconn.Listen(1 << 20)
	return p.listener, nil
}

func (p *pipePort) dial(ctx context.Context) (net.Conn, error) {
	p.mu.Lock()
	l := p.listener
	p.mu.Unlock()
	return l.DialContext(ctx)
}

type player struct {
	client *telemetry.Client
	links  []catalog.Link
	frames []*pb.TelemetryStreamResponse
}

func (p *player) connect(ctx context.Context, dial func(context.Context) (net.Conn, error), secret string) {
	p.client = telemetry.New(telemetry.Options{
		Dial: dial,
		Candidates: func() ([]passphrase.Candidate, error) {
			return []passphrase.Candidate{{Secret: passphrase.NewSecret(secret), Source: passphrase.SourceFile}}, nil
		},
		Forget:    func() {},
		OnFrame:   func(f *pb.TelemetryStreamResponse) { p.frames = append(p.frames, f) },
		OnLink:    func(l catalog.Link) { p.links = append(p.links, l) },
		OnActions: func([]string) {},
		Log:       func(string) {},
	})
	p.client.Run(ctx)
}

func playFor(t *testing.T, session []telemetrytest.Moment, d time.Duration, while func(*player)) (*player, string) {
	t.Helper()
	p, out := &player{}, &lockedBuffer{}
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		s, port := newSimulator(session, out, gameIsOff), &pipePort{}
		s.listen = port.listen
		var running sync.WaitGroup
		running.Go(func() {
			if err := s.run(ctx, "127.0.0.1:0"); err != nil {
				t.Error(err)
			}
		})
		time.Sleep(time.Second)
		running.Go(func() { p.connect(ctx, port.dial, acceptedPassphrase) })
		time.Sleep(d - time.Second)
		synctest.Wait()
		if while != nil {
			while(p)
		}
		cancel()
		running.Wait()
	})
	return p, out.String()
}

func TestSessionStartsAgain(t *testing.T) {
	p, out := playFor(t, builtIn(t), 150*time.Second, nil)
	if got := strings.Count(out, "main menu"); got != 3 {
		t.Errorf("%d main menus in\n%s", got, out)
	}
	last := uint64(0)
	for _, f := range p.frames {
		if n := f.GetHeader().GetSequence(); n <= last {
			t.Fatalf("sequence %d after %d", n, last)
		} else {
			last = n
		}
	}
	if len(p.frames) < 2000 || !slices.Equal(p.links, []catalog.Link{catalog.LinkConnected}) {
		t.Errorf("%d frames, links %v", len(p.frames), p.links)
	}
}

func TestMomentWithoutFrameSwitchesTheGameOff(t *testing.T) {
	session := []telemetrytest.Moment{
		{At: 0, Frame: frametest.Pilot()},
		{At: 5 * time.Second},
		{At: 20 * time.Second, Frame: frametest.OnFoot()},
	}
	p, out := playFor(t, session, 27*time.Second, nil)
	want := []catalog.Link{catalog.LinkConnected, catalog.LinkOffline, catalog.LinkConnected}
	if !slices.Equal(p.links, want) {
		t.Errorf("links %v, want %v", p.links, want)
	}
	if !strings.Contains(out, "the game is off") {
		t.Error(out)
	}
}

func TestPressedActionIsPrintedAndShown(t *testing.T) {
	session := []telemetrytest.Moment{{At: 0, Frame: frametest.Pilot()}, {At: time.Minute, Frame: frametest.Pilot()}}
	p, out := playFor(t, session, 10*time.Second, func(p *player) {
		for _, action := range []string{gearAction, "v_invoke_ping"} {
			if _, err := p.client.Trigger(context.Background(), action); err != nil {
				t.Error(err)
			}
		}
		time.Sleep(time.Second)
		synctest.Wait()
	})
	for _, want := range []string{"action v_toggle_landing_system: gear up\n", "action v_invoke_ping\n"} {
		if strings.Count(out, want) != 1 {
			t.Errorf("not once %q in\n%s", want, out)
		}
	}
	last := p.frames[len(p.frames)-1]
	if got := last.GetVehicle().GetState().GetFlight().GetState().GetGear(); got != gearUp {
		t.Errorf("gear %v", got)
	}
}

func TestOutputHoldsNoReceivedPassphrase(t *testing.T) {
	const wrong = "invented-wrong-passphrase"
	out := &lockedBuffer{}
	s := newSimulator(builtIn(t), out, gameIsOff)
	port := &pipePort{}
	s.listen = port.listen
	ctx, cancel := context.WithCancel(t.Context())
	var running sync.WaitGroup
	defer running.Wait()
	defer cancel()
	running.Go(func() { s.run(ctx, "127.0.0.1:0") })
	waitFor(t, out, "main menu")
	for _, secret := range []string{wrong, acceptedPassphrase} {
		running.Go(func() { new(player).connect(ctx, port.dial, secret) })
	}
	waitFor(t, out, "passphrase accepted")
	waitFor(t, out, "passphrase refused")
	s.answered(telemetrytest.Answered{Method: telemetrytest.Trigger, Action: wrong, Accepted: true})
	for _, secret := range []string{wrong, acceptedPassphrase} {
		if strings.Contains(out.String(), secret) {
			t.Errorf("%q in\n%s", secret, out)
		}
	}
}

func waitFor(t *testing.T, out *lockedBuffer, want string) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); !strings.Contains(out.String(), want); {
		if time.Now().After(deadline) {
			t.Fatalf("no %q in\n%s", want, out)
		}
		time.Sleep(time.Millisecond)
	}
}

func TestDoesNotStartBesideTheGame(t *testing.T) {
	s := newSimulator(builtIn(t), &lockedBuffer{}, func() bool { return true })
	s.listen = func(string) (net.Listener, error) {
		t.Error("the port was opened")
		return nil, errors.New("not in this test")
	}
	if err := s.run(t.Context(), "127.0.0.1:0"); err != errGameRuns {
		t.Errorf("got %v", err)
	}
}

func TestDoesNotStartWhenThePortIsInUse(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	s := newSimulator(builtIn(t), &lockedBuffer{}, gameIsOff)
	if err := s.run(t.Context(), l.Addr().String()); err != errPortInUse {
		t.Errorf("got %v", err)
	}
}

func TestStopsWhenTheGameIsStarted(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		s := newSimulator(builtIn(t), &lockedBuffer{}, func() bool { return time.Since(start) > 10*time.Second })
		s.listen = new(pipePort).listen
		if err := s.run(t.Context(), "127.0.0.1:0"); err != errGameStarted {
			t.Errorf("got %v", err)
		}
		if took := time.Since(start); took > 10*time.Second+2*lookForGame {
			t.Errorf("stopped after %v", took)
		}
	})
}

func TestListensOnThisPCOnly(t *testing.T) {
	out := &lockedBuffer{}
	s := newSimulator(builtIn(t), out, gameIsOff)
	ctx, cancel := context.WithCancel(t.Context())
	var running sync.WaitGroup
	defer running.Wait()
	defer cancel()
	running.Go(func() { s.run(ctx, "127.0.0.1:0") })
	waitFor(t, out, "fake game on 127.0.0.1:")
	if host, _, err := net.SplitHostPort(telemetry.Addr); err != nil || host != "127.0.0.1" {
		t.Errorf("the game's address is %s", telemetry.Addr)
	}
}
