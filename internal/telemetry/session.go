package telemetry

import (
	"context"
	"errors"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/passphrase"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
)

const (
	maxMessageBytes = 1 << 20
	maxHeaderBytes  = 16 << 10
)

var errDialedBefore = errors.New("a session has one connection")

func (l *loop) session(ctx context.Context, candidate passphrase.Candidate) outcome {
	conn, err := connect(l.Dial, candidate.Secret)
	if err != nil {
		l.report.show(catalog.LinkOffline, lineWaiting(err))
		return ended
	}
	defer conn.Close()

	game := pb.NewGameTelemetryServiceClient(conn)
	actions, err := listActions(ctx, game)
	if err != nil {
		result := listOutcome(err, conn.GetState())
		switch result {
		case noPassphraseYet:
			l.report.show(catalog.LinkNoPassphrase, lineNoPassphraseYet)
		case ended:
			l.report.show(catalog.LinkOffline, lineWaiting(err))
		}
		return result
	}

	ctx, end := context.WithCancelCause(ctx)
	defer end(nil)
	l.live.Store(newLiveSession(ctx, end, conn, actions))
	l.OnActions(actions)
	if candidate.Source == passphrase.SourceProfile && l.refusedThisRound.holdsFile() {
		l.report.log(lineFileRefused)
	}
	l.report.show(catalog.LinkConnected, lineConnected(candidate.Source))

	err = l.stream(ctx, game)
	l.live.Store(nil)
	if endedByTrigger := context.Cause(ctx); endedByTrigger != nil {
		err = endedByTrigger
	}
	end(nil)
	l.report.show(catalog.LinkOffline, lineDisconnected(err))
	return streamOutcome(err)
}

func connect(dial func(context.Context) (net.Conn, error), secret passphrase.Secret) (*grpc.ClientConn, error) {
	return grpc.NewClient("passthrough:///"+Addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithPerRPCCredentials(bearer{secret}),
		grpc.WithContextDialer(dialOnce(dial)),
		grpc.WithDisableRetry(),
		grpc.WithMaxHeaderListSize(maxHeaderBytes),
		grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(maxMessageBytes)),
	)
}

func dialOnce(dial func(context.Context) (net.Conn, error)) func(context.Context, string) (net.Conn, error) {
	var dialed atomic.Bool
	return func(ctx context.Context, _ string) (net.Conn, error) {
		if dialed.Swap(true) {
			return nil, errDialedBefore
		}
		return dial(ctx)
	}
}

type sentKey struct{}

func sendOnce(ctx context.Context) context.Context {
	return context.WithValue(ctx, sentKey{}, new(atomic.Bool))
}

type bearer struct{ secret passphrase.Secret }

func (b bearer) GetRequestMetadata(ctx context.Context, _ ...string) (map[string]string, error) {
	if sent, once := ctx.Value(sentKey{}).(*atomic.Bool); once && sent.Swap(true) {
		return nil, errSentBefore
	}
	return map[string]string{"authorization": "Bearer " + b.secret.Reveal()}, nil
}

func (bearer) RequireTransportSecurity() bool { return false }

type received struct {
	frame *pb.TelemetryStreamResponse
	err   error
}

func (l *loop) stream(ctx context.Context, game pb.GameTelemetryServiceClient) error {
	ctx, stop := context.WithCancel(ctx)
	from := make(chan received)
	var receiver sync.WaitGroup
	defer receiver.Wait()
	defer stop()
	receiver.Go(func() { receive(ctx, game, from) })

	silence := time.NewTimer(l.Waits.Stale)
	silence.Stop()
	defer silence.Stop()
	var frames sequence
	stale := false
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-l.report.linkLineDue.C:
			l.report.logLinkLine()
		case <-silence.C:
			stale = true
			l.report.show(catalog.LinkStale, lineStale)
		case r := <-from:
			if r.err != nil {
				return r.err
			}
			if !frames.isNew(r.frame) {
				continue
			}
			silence.Stop()
			framesMustFollow := inPlay(r.frame)
			if stale {
				stale = false
				l.report.show(catalog.LinkConnected, lineFresh)
			}
			l.OnFrame(r.frame)
			if framesMustFollow {
				silence.Reset(l.Waits.Stale)
			}
		}
	}
}

func receive(ctx context.Context, game pb.GameTelemetryServiceClient, to chan<- received) {
	stream, err := game.TelemetryStream(ctx, &pb.TelemetryStreamRequest{})
	for {
		var r received
		if err == nil {
			r.frame, err = stream.Recv()
		}
		r.err = err
		select {
		case to <- r:
		case <-ctx.Done():
			return
		}
		if err != nil {
			return
		}
	}
}

type sequence struct {
	last  uint64
	known bool
}

func (s *sequence) isNew(f *pb.TelemetryStreamResponse) bool {
	header := f.GetHeader()
	if header == nil {
		return true
	}
	if s.known && header.GetSequence() == s.last {
		return false
	}
	s.last, s.known = header.GetSequence(), true
	return true
}

func inPlay(f *pb.TelemetryStreamResponse) bool {
	return f.GetGame().GetState() == pb.GameState_GAME_STATE_IN_GAME && !f.GetGame().GetMenuOpen()
}
