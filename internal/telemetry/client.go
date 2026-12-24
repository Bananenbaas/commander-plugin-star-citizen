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
	Refused, AllRefused, Exhausted, Offline, Stale time.Duration
}

var DefaultWaits = Waits{
	Refused:    1 * time.Second,
	AllRefused: 10 * time.Second,
	Exhausted:  2 * time.Second,
	Offline:    5 * time.Second,
	Stale:      5 * time.Second,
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
		Stale:      cmp.Or(o.Waits.Stale, DefaultWaits.Stale),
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
	for sleep(ctx, l.step(ctx)) {
	}
}

func sleep(ctx context.Context, d time.Duration) (goOn bool) {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return ctx.Err() == nil
	}
}

type loop struct {
	Options
	live       *atomic.Pointer[liveSession]
	report     *reporter
	refused    round
	emptyLooks int
}

func (l *loop) step(ctx context.Context) (wait time.Duration) {
	candidates, err := l.look(ctx)
	if len(candidates) == 0 {
		l.refused = nil
		if gameHasNoPassphrase(err) {
			l.emptyLooks++
		} else {
			l.emptyLooks = 0
		}
		l.report.show(nothingFound(err, l.emptyLooks))
		return l.Waits.Offline
	}
	l.emptyLooks = 0

	candidate, ok := l.refused.next(candidates)
	if !ok {
		l.refused = nil
		l.report.show(catalog.LinkWrongPassphrase, lineWrongPassphrase)
		l.Forget()
		return l.Waits.AllRefused
	}

	result := l.session(ctx, candidate)
	l.refused = l.refused.after(candidate, result)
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
