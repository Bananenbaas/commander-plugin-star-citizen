package telemetry

import (
	"context"
	"errors"
	"io"
	"testing"
	"testing/synctest"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/connectivity"
	"google.golang.org/grpc/status"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/frametest"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/passphrase"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
)

func TestListOutcome(t *testing.T) {
	const up, down = connectivity.Ready, connectivity.TransientFailure
	for _, tt := range []struct {
		code       codes.Code
		connection connectivity.State
		want       outcome
	}{
		{codes.Unauthenticated, up, refused},
		{codes.ResourceExhausted, up, exhausted},
		{codes.Unavailable, up, noPassphraseYet},
		{codes.Unavailable, down, ended},
		{codes.Unavailable, connectivity.Idle, ended},
		{codes.Unavailable, connectivity.Connecting, ended},
		{codes.DeadlineExceeded, up, ended},
		{codes.Internal, up, ended},
		{codes.Unimplemented, up, ended},
		{codes.Canceled, down, ended},
	} {
		if got := listOutcome(status.Error(tt.code, ""), tt.connection); got != tt.want {
			t.Errorf("%v while %v: got %d, want %d", tt.code, tt.connection, got, tt.want)
		}
	}
}

func TestConnectionLost(t *testing.T) {
	unavailable := status.Error(codes.Unavailable, "")
	for _, tt := range []struct {
		err        error
		connection connectivity.State
		want       bool
	}{
		{unavailable, connectivity.Ready, false},
		{unavailable, connectivity.Idle, true},
		{unavailable, connectivity.Connecting, true},
		{unavailable, connectivity.TransientFailure, true},
		{status.Error(codes.DeadlineExceeded, ""), connectivity.TransientFailure, false},
		{ErrNotListed, connectivity.Idle, false},
		{nil, connectivity.Idle, false},
	} {
		if got := connectionLost(tt.err, tt.connection); got != tt.want {
			t.Errorf("%v while %v: got %v, want %v", tt.err, tt.connection, got, tt.want)
		}
	}
}

func TestGivesReason(t *testing.T) {
	for line, want := range map[string]bool{
		noLine:     false,
		lineNoGame: false,
		lineWaiting(status.Error(codes.Unavailable, "")):   false,
		lineWaiting(status.Error(codes.Unimplemented, "")): true,
		lineNoPassphrase: true,
		lineNoGameFolder: true,
	} {
		if got := givesReason(line); got != want {
			t.Errorf("%q: got %v, want %v", line, got, want)
		}
	}
}

func TestStreamOutcome(t *testing.T) {
	for _, tt := range []struct {
		err  error
		want outcome
	}{
		{io.EOF, ended},
		{status.Error(codes.Unauthenticated, ""), refused},
		{status.Error(codes.ResourceExhausted, ""), ended},
		{status.Error(codes.Unavailable, ""), ended},
	} {
		if got := streamOutcome(tt.err); got != tt.want {
			t.Errorf("%v: got %d, want %d", tt.err, got, tt.want)
		}
	}
}

func TestEveryOutcomeWaits(t *testing.T) {
	for o, want := range map[outcome]time.Duration{
		ended:           5 * time.Second,
		refused:         1 * time.Second,
		exhausted:       2 * time.Second,
		noPassphraseYet: 5 * time.Second,
	} {
		if got := DefaultWaits.after(o); got != want {
			t.Errorf("outcome %d: got %v, want %v", o, got, want)
		}
	}
}

func TestRefusedCandidates(t *testing.T) {
	file, profile := fromFile("a"), fromProfile("b")
	both := []passphrase.Candidate{file, profile}
	for _, tt := range []struct {
		name   string
		before refusedCandidates
		offers []passphrase.Candidate
		want   string
	}{
		{"new round", nil, both, "a"},
		{"first refused", refusedCandidates{file}, both, "b"},
		{"both refused", refusedCandidates{file, profile}, both, ""},
		{"same value from another source", refusedCandidates{fromProfile("a")}, both, "b"},
		{"changed file", refusedCandidates{file}, []passphrase.Candidate{fromFile("c"), profile}, "c"},
	} {
		got, ok := tt.before.next(tt.offers)
		if got.Secret.Reveal() != tt.want || ok != (tt.want != "") {
			t.Errorf("%s: got %q, %v, want %q", tt.name, got.Secret.Reveal(), ok, tt.want)
		}
	}
	for o, want := range map[outcome]int{refused: 2, exhausted: 1, ended: 0, noPassphraseYet: 0} {
		if got := len(refusedCandidates{file}.after(profile, o)); got != want {
			t.Errorf("outcome %d: %d refused values remembered, want %d", o, got, want)
		}
	}
	if !(refusedCandidates{profile, file}).holdsFile() || (refusedCandidates{profile}).holdsFile() {
		t.Error("holdsFile is wrong")
	}
}

func TestNothingFound(t *testing.T) {
	const offline, noPassphrase = catalog.LinkOffline, catalog.LinkNoPassphrase
	for _, tt := range []struct {
		err   error
		looks int
		link  catalog.Link
		line  string
	}{
		{passphrase.ErrNoGame, 0, offline, lineNoGame},
		{nil, 0, offline, lineNoGame},
		{errors.New("another"), 0, offline, lineNoGame},
		{passphrase.ErrNoPassphrase, 1, offline, noLine},
		{passphrase.ErrNoPassphrase, 2, noPassphrase, lineNoPassphrase},
		{passphrase.ErrNoGameFolder, 1, offline, noLine},
		{passphrase.ErrNoGameFolder, 3, noPassphrase, lineNoGameFolder},
	} {
		if link, line := nothingFound(tt.err, tt.looks); link != tt.link || line != tt.line {
			t.Errorf("%v at look %d: got %s %q", tt.err, tt.looks, linkNames[link], line)
		}
	}
}

func TestSequence(t *testing.T) {
	var s sequence
	for i, tt := range []struct {
		frame *pb.TelemetryStreamResponse
		want  bool
	}{
		{inMenu(0), true},
		{inMenu(0), false},
		{inMenu(7), true},
		{inMenu(7), false},
		{&pb.TelemetryStreamResponse{}, true},
		{&pb.TelemetryStreamResponse{}, true},
		{inMenu(7), false},
		{inMenu(6), true},
		{inMenu(7), true},
	} {
		if got := s.isNew(tt.frame); got != tt.want {
			t.Errorf("frame %d: got %v, want %v", i, got, tt.want)
		}
	}
}

func TestLongestSilence(t *testing.T) {
	paused := frametest.Pilot()
	paused.Game.MenuOpen = true
	for name, tt := range map[string]struct {
		frame *pb.TelemetryStreamResponse
		want  time.Duration
	}{
		"flying":    {frametest.Pilot(), 5 * time.Second},
		"on foot":   {frametest.OnFoot(), 5 * time.Second},
		"paused":    {paused, 30 * time.Second},
		"loading":   {frametest.Loading(), 5 * time.Minute},
		"main menu": {frametest.Menu(), 0},
		"empty":     {&pb.TelemetryStreamResponse{}, 0},
	} {
		if got := DefaultWaits.longestSilenceAfter(tt.frame); got != tt.want {
			t.Errorf("%s: got %v, want %v", name, got, tt.want)
		}
	}
}

func TestLinesFitInCommandersLog(t *testing.T) {
	long := status.Error(codes.FailedPrecondition, "")
	for _, line := range []string{
		lineNoGame, lineNoPassphrase, lineNoGameFolder, lineNoPassphraseYet, lineWrongPassphrase,
		lineFileRefused, lineNotAnswering, lineStale, lineFresh, lineWaiting(long), lineDisconnected(long),
		lineConnected(passphrase.SourceFile), lineConnected(passphrase.SourceProfile),
	} {
		if len(line) == 0 || len(line) > 200 {
			t.Errorf("%d characters: %q", len(line), line)
		}
	}
}

func TestSameLineOncePerMinute(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		var lines []string
		r := newReporter(ctx, nil, func(line string) { lines = append(lines, line) })
		start := time.Now()
		for time.Since(start) <= 2*time.Minute {
			r.log("a")
			time.Sleep(time.Second)
		}
		r.log("b")
		cancel()
		r.log("c")
		(&rig{t: t}).same("lines", lines, []string{"a", "a", "a", "b"})
	})
}
