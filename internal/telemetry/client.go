package telemetry

import (
	"cmp"
	"context"
	"net"
	"sync/atomic"
	"time"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/passphrase"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
)

const Addr = "127.0.0.1:2942"

type Waits struct {
	Refused, AllRefused, Exhausted, Offline time.Duration
	Unanswered                              time.Duration
	Stale, StaleWithMenuOpen, StaleLoading  time.Duration
}

var DefaultWaits = Waits{
	Refused:    1 * time.Second,
	AllRefused: 10 * time.Second,
	Exhausted:  2 * time.Second,
	Offline:    5 * time.Second,

	Unanswered: 2 * time.Minute,

	Stale:             5 * time.Second,
	StaleWithMenuOpen: 30 * time.Second,
	StaleLoading:      5 * time.Minute,
}

type Options struct {
	Dial       func(context.Context) (net.Conn, error)
	Candidates func() ([]passphrase.Candidate, error)
	Forget     func()
	OnFrame    func(*pb.TelemetryStreamResponse)
	OnLink     func(catalog.Link)
	OnActions  func(names []string)
	Log        func(string)
	Waits      Waits
}

type Client struct {
	options Options
	live    atomic.Pointer[liveSession]
}

func New(o Options) *Client {
	if o.Dial == nil {
		o.Dial = dialGame
	}
	o.Waits = Waits{
		Refused:    cmp.Or(o.Waits.Refused, DefaultWaits.Refused),
		AllRefused: cmp.Or(o.Waits.AllRefused, DefaultWaits.AllRefused),
		Exhausted:  cmp.Or(o.Waits.Exhausted, DefaultWaits.Exhausted),
		Offline:    cmp.Or(o.Waits.Offline, DefaultWaits.Offline),

		Unanswered: cmp.Or(o.Waits.Unanswered, DefaultWaits.Unanswered),

		Stale:             cmp.Or(o.Waits.Stale, DefaultWaits.Stale),
		StaleWithMenuOpen: cmp.Or(o.Waits.StaleWithMenuOpen, DefaultWaits.StaleWithMenuOpen),
		StaleLoading:      cmp.Or(o.Waits.StaleLoading, DefaultWaits.StaleLoading),
	}
	return &Client{options: o}
}

func dialGame(ctx context.Context) (net.Conn, error) {
	return new(net.Dialer).DialContext(ctx, "tcp", Addr)
}

func (c *Client) Run(ctx context.Context) {
	l := &loop{
		Options: c.options,
		live:    &c.live,
		report:  newReporter(ctx, c.options.OnLink, c.options.Log),
	}
	for l.sleep(ctx, l.step(ctx)) {
	}
}

type loop struct {
	Options
	live             *atomic.Pointer[liveSession]
	report           *reporter
	refusedThisRound refusedCandidates
	emptyLooks       int
	unansweredSince  time.Time
}

func (l *loop) sleep(ctx context.Context, d time.Duration) (goOn bool) {
	timer := time.NewTimer(d)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return false
		case <-l.report.linkLineDue.C:
			l.report.logLinkLine()
		case <-timer.C:
			return ctx.Err() == nil
		}
	}
}

func (l *loop) step(ctx context.Context) (wait time.Duration) {
	candidates, err := l.look(ctx)
	if len(candidates) == 0 {
		l.refusedThisRound = nil
		l.unansweredSince = time.Time{}
		if gameHasNoPassphrase(err) {
			l.emptyLooks++
		} else {
			l.emptyLooks = 0
		}
		l.report.show(nothingFound(err, l.emptyLooks))
		return l.Waits.Offline
	}
	l.emptyLooks = 0

	candidate, ok := l.refusedThisRound.next(candidates)
	if !ok {
		l.refusedThisRound = nil
		l.report.show(catalog.LinkWrongPassphrase, lineWrongPassphrase)
		l.Forget()
		return l.Waits.AllRefused
	}

	result := l.session(ctx, candidate)
	l.refusedThisRound = l.refusedThisRound.after(candidate, result)
	return l.Waits.after(result)
}

func (l *loop) look(ctx context.Context) ([]passphrase.Candidate, error) {
	type answer struct {
		candidates []passphrase.Candidate
		err        error
	}
	found := make(chan answer, 1)
	go func() {
		candidates, err := l.Candidates()
		found <- answer{candidates, err}
	}()
	select {
	case a := <-found:
		return a.candidates, a.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
