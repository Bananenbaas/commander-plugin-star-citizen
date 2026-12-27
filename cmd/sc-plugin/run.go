package main

import (
	"context"
	"errors"
	"io"
	"net"
	"sync"
	"time"

	"github.com/Bananenbaas/commander-plugins/protocol"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/outbox"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/passphrase"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/telemetry"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/texts"
)

const (
	tickEvery = 100 * time.Millisecond
	endLimit  = 250 * time.Millisecond
)

const lineFileIgnored = "passphrase.txt is ignored: it must contain one line of up to 128 characters, with only English letters, digits, spaces or common symbols"

type deps struct {
	candidates  func() ([]passphrase.Candidate, error)
	forget      func()
	fileIgnored func() bool
	dial        func(context.Context) (net.Conn, error)
	waits       telemetry.Waits
	onFrame     func(*pb.TelemetryStreamResponse)
	texts       *texts.Texts
}

func run(ctx context.Context, in io.Reader, out io.Writer, d deps) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	conn := protocol.New(in, out)
	commander := newInput(conn)
	go commander.read(ctx)
	var features []string
	select {
	case features = <-commander.features:
	case err := <-commander.ended:
		return err
	case <-ctx.Done():
		return nil
	}

	board, box := catalog.New(d.texts), outbox.New(conn)
	game := newGameLink()
	client := telemetry.New(telemetry.Options{
		Dial:       d.dial,
		Candidates: loggingIgnoredFile(d, box.Log),
		Forget:     d.forget,
		OnFrame:    func(f *pb.TelemetryStreamResponse) { handOver(ctx, game.frames, f) },
		OnLink:     func(l catalog.Link) { handOver(ctx, game.links, l) },
		OnActions:  loggingFirstList(box.Log),
		Log:        box.Log,
		Waits:      d.waits,
	})
	worker := newWorker(client.Trigger, d.texts, features, box.Log)
	outputEnded := make(chan error, 1)

	var running sync.WaitGroup
	hello := board.Hello(features)
	running.Go(func() { outputEnded <- write(ctx, conn, hello, box) })
	box.Put(board.Link(catalog.LinkOffline, time.Now()))
	box.Log("SC Link " + version)
	running.Go(func() { client.Run(ctx) })
	running.Go(func() { worker.run(ctx) })

	l := &loop{
		board:       board,
		box:         box,
		worker:      worker,
		onFrame:     d.onFrame,
		faults:      newFaults("a frame", box.Log),
		loggedLines: make(map[string]bool),
	}
	err := l.run(ctx, commander, game, outputEnded)
	cancel()
	waitAtMost(endLimit, &running)
	return err
}

func write(ctx context.Context, conn *protocol.Conn, hello protocol.Hello, box *outbox.Outbox) error {
	if err := conn.SendHello(hello); err != nil {
		return err
	}
	return box.Run(ctx)
}

func waitAtMost(limit time.Duration, running *sync.WaitGroup) {
	ended := make(chan struct{})
	go func() {
		running.Wait()
		close(ended)
	}()
	select {
	case <-ended:
	case <-time.After(limit):
	}
}

func handOver[T any](ctx context.Context, to chan<- T, what T) {
	select {
	case to <- what:
	case <-ctx.Done():
	}
}

func loggingIgnoredFile(d deps, log func(string)) func() ([]passphrase.Candidate, error) {
	ignoredBefore := false
	return func() ([]passphrase.Candidate, error) {
		ignored := d.fileIgnored()
		if ignored && !ignoredBefore {
			log(lineFileIgnored)
		}
		ignoredBefore = ignored
		return d.candidates()
	}
}

func loggingFirstList(log func(string)) func([]string) {
	logged := false
	return func(offered []string) {
		if logged || len(offered) == 0 {
			return
		}
		logged = true
		for _, line := range actionListLines(offered) {
			log(line)
		}
	}
}

type input struct {
	conn     *protocol.Conn
	features chan []string
	presses  chan press
	ended    chan error
}

func newInput(conn *protocol.Conn) *input {
	return &input{
		conn:     conn,
		features: make(chan []string, 1),
		presses:  make(chan press),
		ended:    make(chan error, 1),
	}
}

func (i *input) read(ctx context.Context) {
	greeted := false
	for {
		m, err := i.conn.Next()
		switch {
		case errors.Is(err, protocol.ErrBadLine):
		case errors.Is(err, io.EOF):
			i.ended <- nil
			return
		case err != nil:
			i.ended <- err
			return
		case m.Hello != nil && !greeted:
			greeted = true
			i.features <- m.Hello.Features
		case m.Action != nil && greeted:
			handOver(ctx, i.presses, press{m.Action.ID, time.Now()})
		}
	}
}

type gameLink struct {
	links  chan catalog.Link
	frames chan *pb.TelemetryStreamResponse
}

func newGameLink() gameLink {
	return gameLink{links: make(chan catalog.Link), frames: make(chan *pb.TelemetryStreamResponse)}
}

type loop struct {
	board       *catalog.Catalog
	box         *outbox.Outbox
	worker      *worker
	onFrame     func(*pb.TelemetryStreamResponse)
	faults      *faults
	link        catalog.Link
	loggedLines map[string]bool
}

func (l *loop) run(ctx context.Context, commander *input, game gameLink, outputEnded <-chan error) error {
	ticker := time.NewTicker(tickEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case err := <-commander.ended:
			return err
		case err := <-outputEnded:
			return err
		case p := <-commander.presses:
			l.report(result{p.actionID, l.worker.offer(p)})
		case r := <-l.worker.failures:
			l.report(r)
		case link := <-game.links:
			l.showLink(link)
		case f := <-game.frames:
			l.showFrame(f)
		case <-ticker.C:
			l.tick()
		}
	}
}

func (l *loop) showLink(link catalog.Link) {
	if link == catalog.LinkConnected && l.link != catalog.LinkStale {
		clear(l.loggedLines)
	}
	l.link = link
	l.box.Put(l.board.Link(link, time.Now()))
}

func (l *loop) showFrame(f *pb.TelemetryStreamResponse) {
	l.faults.contain(func() {
		if l.onFrame != nil {
			l.onFrame(f)
		}
		l.box.Put(l.board.Frame(f, time.Now()))
	})
}

func (l *loop) tick() {
	l.faults.contain(func() { l.box.Put(l.board.Tick(time.Now())) })
}

func (l *loop) report(r result) {
	if !r.failed {
		return
	}
	if protocol.ValidID(r.actionID) {
		l.box.Fail(protocol.Failure{ID: r.actionID, Reason: r.reason})
	}
	l.logOncePerConnection(r.line)
}

func (l *loop) logOncePerConnection(line string) {
	if line == noLine || l.loggedLines[line] {
		return
	}
	l.loggedLines[line] = true
	l.box.Log(line)
}
