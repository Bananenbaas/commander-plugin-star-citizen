package telemetry

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"sync"
	"time"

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

var actionName = regexp.MustCompile(`^[A-Za-z0-9_]{1,64}$`)

type liveSession struct {
	ctx  context.Context
	game pb.GameTelemetryServiceClient

	mu         sync.Mutex
	actions    []string
	askedAgain time.Time
}

func newLiveSession(ctx context.Context, game pb.GameTelemetryServiceClient, actions []string) *liveSession {
	return &liveSession{ctx: ctx, game: game, actions: slices.Clone(actions)}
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
	return answer, triggerFailure(err, s.ctx.Err() != nil)
}

func (s *liveSession) trigger(ctx context.Context, gameAction string) (pb.TriggerGameActionStatus, error) {
	if err := s.checkListed(ctx, gameAction); err != nil {
		return pb.TriggerGameActionStatus_TRIGGER_GAME_ACTION_STATUS_UNSPECIFIED, err
	}
	answer, err := s.game.TriggerGameAction(ctx, &pb.TriggerGameActionRequest{ActionName: gameAction})
	return answer.GetStatus(), err
}

func (s *liveSession) checkListed(ctx context.Context, gameAction string) error {
	listed, askAgain := s.lookUp(gameAction)
	if listed {
		return nil
	}
	if !askAgain {
		return ErrNotListed
	}
	actions, err := listActions(ctx, s.game)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.actions = actions
	if !slices.Contains(actions, gameAction) {
		return ErrNotListed
	}
	return nil
}

func (s *liveSession) lookUp(gameAction string) (listed, askAgain bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if slices.Contains(s.actions, gameAction) {
		return true, false
	}
	if !s.askedAgain.IsZero() && time.Since(s.askedAgain) < askAgainAfter {
		return false, false
	}
	s.askedAgain = time.Now()
	return false, true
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
