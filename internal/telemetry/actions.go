package telemetry

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
)

const (
	listLimit     = 5 * time.Second
	askAgainAfter = 10 * time.Second
)

var (
	ErrNotConnected = errors.New("the game is not connected")
	ErrNotListed    = errors.New("the game does not offer this action")
)

var (
	errConnectionLost = status.Error(codes.Unavailable, "the connection takes no more calls")
	errSentBefore     = status.Error(codes.Unavailable, "an action is sent once")
)

var actionName = regexp.MustCompile(`^[A-Za-z0-9_]{1,64}$`)

type liveSession struct {
	ctx  context.Context
	end  context.CancelCauseFunc
	conn *grpc.ClientConn
	game pb.GameTelemetryServiceClient

	mu      sync.Mutex
	actions []string

	changedLists chan []string

	asking     chan struct{}
	askedAgain time.Time
	askFailure error
}

func newLiveSession(ctx context.Context, end context.CancelCauseFunc, conn *grpc.ClientConn, actions []string) *liveSession {
	return &liveSession{
		ctx:     ctx,
		end:     end,
		conn:    conn,
		game:    pb.NewGameTelemetryServiceClient(conn),
		actions: slices.Clone(actions),

		changedLists: make(chan []string, 1),

		asking: make(chan struct{}, 1),
	}
}

func (c *Client) Trigger(ctx context.Context, gameAction string) (pb.TriggerGameActionStatus, error) {
	s := c.live.Load()
	if s == nil {
		return pb.TriggerGameActionStatus_TRIGGER_GAME_ACTION_STATUS_UNSPECIFIED, ErrNotConnected
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stopWatching := context.AfterFunc(s.ctx, cancel)
	defer stopWatching()

	answer, err := s.trigger(ctx, gameAction)
	if connectionLost(err, s.conn.GetState()) {
		s.end(errConnectionLost)
	}
	return answer, triggerFailure(err, s.ctx.Err() != nil)
}

func (s *liveSession) trigger(ctx context.Context, gameAction string) (pb.TriggerGameActionStatus, error) {
	if err := s.checkListed(ctx, gameAction); err != nil {
		return pb.TriggerGameActionStatus_TRIGGER_GAME_ACTION_STATUS_UNSPECIFIED, err
	}
	answer, err := s.game.TriggerGameAction(sendOnce(ctx), &pb.TriggerGameActionRequest{ActionName: gameAction})
	return answer.GetStatus(), err
}

func (s *liveSession) checkListed(ctx context.Context, gameAction string) error {
	if s.lists(gameAction) {
		return nil
	}
	select {
	case s.asking <- struct{}{}:
		defer func() { <-s.asking }()
	case <-ctx.Done():
	}
	if err := ctx.Err(); err != nil {
		return status.FromContextError(err).Err()
	}
	if s.askedAgain.IsZero() || time.Since(s.askedAgain) >= askAgainAfter {
		s.askAgain(ctx)
	}
	switch {
	case s.lists(gameAction):
		return nil
	case s.askFailure != nil:
		return s.askFailure
	}
	return ErrNotListed
}

func (s *liveSession) lists(gameAction string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Contains(s.actions, gameAction)
}

func (s *liveSession) askAgain(ctx context.Context) {
	s.askedAgain = time.Now()
	actions, err := listActions(ctx, s.game)
	s.askFailure = err
	if err != nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if slices.Equal(actions, s.actions) {
		return
	}
	s.actions = actions
	select {
	case s.changedLists <- actions:
	default:
	}
}

func triggerFailure(err error, sessionEnded bool) error {
	switch {
	case err == nil || errors.Is(err, ErrNotListed):
		return err
	case sessionEnded || status.Code(err) == codes.Unavailable:
		return ErrNotConnected
	}
	return status.Error(status.Code(err), codeName(err))
}

func listActions(ctx context.Context, game pb.GameTelemetryServiceClient) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, listLimit)
	defer cancel()
	list, err := game.ListTriggerableActions(ctx, &pb.ListTriggerableActionsRequest{})
	return usableActions(list.GetActions()), err
}

func usableActions(list []*pb.TriggerableAction) []string {
	var names []string
	for _, a := range list {
		if actionName.MatchString(a.GetActionName()) {
			names = append(names, a.GetActionName())
		}
	}
	return names
}
