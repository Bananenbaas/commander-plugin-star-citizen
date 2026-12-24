package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"slices"
	"sync"
	"time"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/telemetry/telemetrytest"
)

const (
	frameEvery      = 50 * time.Millisecond
	lookForGame     = 2 * time.Second
	lastMomentStays = 3 * time.Second
	dialLimit       = 500 * time.Millisecond
)

var (
	errGameRuns    = errors.New("Star Citizen is running: close it before you start the fake game")
	errGameStarted = errors.New("Star Citizen was started, so the fake game stopped")
	errPortInUse   = errors.New("another program listens on the game's port: close it before you start the fake game")
)

type simulator struct {
	session  []telemetrytest.Moment
	game     *telemetrytest.Fake
	gameRuns func() bool
	listen   func(addr string) (net.Listener, error)
	scene    scene
	journal  journal

	addr            string
	open            bool
	sequence        uint64
	nextLookForGame time.Time
}

func newSimulator(session []telemetrytest.Moment, out io.Writer, gameRuns func() bool) *simulator {
	s := &simulator{
		session:  session,
		game:     telemetrytest.New(),
		gameRuns: gameRuns,
		listen:   func(addr string) (net.Listener, error) { return net.Listen("tcp", addr) },
		journal:  journal{out: out},
	}
	s.game.Accept(acceptedPassphrase)
	s.game.Actions(offeredActions()...)
	s.game.OnAnswer(s.answered)
	return s
}

func offeredActions() []string {
	var names []string
	for _, a := range catalog.Actions {
		names = append(names, a.Game)
	}
	return names
}

func (s *simulator) run(ctx context.Context, addr string) error {
	defer s.game.Close()
	defer context.AfterFunc(ctx, s.game.Close)()
	switch {
	case s.gameRuns():
		return errGameRuns
	case somethingAnswers(addr):
		return errPortInUse
	}
	s.addr = addr
	if err := s.openPort(); err != nil {
		return err
	}
	s.journal.say("fake game on %s", s.addr)
	s.journal.say("Close this before you start the game")
	for {
		if goOn, err := s.playOnce(ctx); !goOn {
			return err
		}
	}
}

func somethingAnswers(addr string) bool {
	conn, err := net.DialTimeout("tcp", addr, dialLimit)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

func (s *simulator) playOnce(ctx context.Context) (goOn bool, err error) {
	start := time.Now()
	for i, moment := range s.session {
		if err := s.show(moment); err != nil {
			return false, err
		}
		until := moment.At + lastMomentStays
		if i+1 < len(s.session) {
			until = s.session[i+1].At
		}
		if goOn, err := s.sendUntil(ctx, start.Add(until)); !goOn {
			return false, err
		}
	}
	return true, nil
}

func (s *simulator) show(moment telemetrytest.Moment) error {
	if moment.GameIsOff() {
		s.closePort()
		s.journal.sayWhenNew("the game is off")
		return nil
	}
	if err := s.openPort(); err != nil {
		return err
	}
	s.scene.change(moment.Frame)
	s.journal.sayWhenNew(describe(s.scene.frame(s.sequence)))
	return nil
}

func (s *simulator) openPort() error {
	if s.open {
		return nil
	}
	l, err := s.listen(s.addr)
	if err != nil {
		return fmt.Errorf("the game's port is not free: %w", err)
	}
	s.addr, s.open = l.Addr().String(), true
	s.game.Start()
	go s.game.Serve(l)
	return nil
}

func (s *simulator) closePort() {
	s.game.Stop()
	s.open = false
}

func (s *simulator) sendUntil(ctx context.Context, end time.Time) (goOn bool, err error) {
	ticker := time.NewTicker(frameEvery)
	defer ticker.Stop()
	for time.Now().Before(end) {
		if s.gameWasStarted() {
			return false, errGameStarted
		}
		if s.open {
			s.sequence++
			s.game.Send(s.scene.frame(s.sequence))
		}
		select {
		case <-ctx.Done():
			return false, nil
		case <-ticker.C:
		}
	}
	return true, nil
}

func (s *simulator) gameWasStarted() bool {
	if time.Now().Before(s.nextLookForGame) {
		return false
	}
	s.nextLookForGame = time.Now().Add(lookForGame)
	return s.gameRuns()
}

func (s *simulator) answered(a telemetrytest.Answered) {
	switch {
	case !a.Accepted:
		s.journal.say("%s: passphrase refused", a.Method)
	case a.Method == telemetrytest.Trigger:
		s.journal.say("action %s", s.press(a.Action))
	default:
		s.journal.say("%s: passphrase accepted", a.Method)
	}
}

func (s *simulator) press(action string) string {
	if !slices.Contains(offeredActions(), action) {
		return "that the fake game does not offer"
	}
	if effect := s.scene.press(action); effect != "" {
		return action + ": " + effect
	}
	return action
}

type journal struct {
	mu   sync.Mutex
	out  io.Writer
	last string
}

func (j *journal) say(format string, args ...any) {
	j.mu.Lock()
	defer j.mu.Unlock()
	fmt.Fprintf(j.out, "%s %s\n", time.Now().Format(time.TimeOnly), fmt.Sprintf(format, args...))
}

func (j *journal) sayWhenNew(scene string) {
	if scene == j.last {
		return
	}
	j.last = scene
	j.say("%s", scene)
}

func describe(f *pb.TelemetryStreamResponse) string {
	switch f.GetGame().GetState() {
	case pb.GameState_GAME_STATE_FRONT_END:
		return "main menu"
	case pb.GameState_GAME_STATE_LOADING:
		return "loading"
	}
	ship := f.GetVehicle().GetState()
	if ship == nil {
		return lowerName(f.GetActor().GetState().GetLocomotion(), "ACTOR_LOCOMOTION_STATE_")
	}
	text := ship.GetName() + ", " + lowerName(f.GetActor().GetState().GetOperatorMode(), "ACTOR_OPERATOR_MODE_") + " mode"
	for _, s := range shipSwitches {
		text += ", " + s.describe(ship)
	}
	if ship.QuantumTravel != nil {
		text += ", quantum drive " + lowerName(ship.QuantumTravel.GetState(), "QUANTUM_TRAVEL_STATE_")
	}
	return text
}
