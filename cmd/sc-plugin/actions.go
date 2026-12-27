package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Bananenbaas/commander-plugins/protocol"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/telemetry"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/texts"
)

const (
	maxWaitingPresses = 8
	maxPressAge       = 500 * time.Millisecond
	actionLimit       = 1 * time.Second
)

const (
	noLine            = ""
	lineUnknownAction = "unknown action"
	lineActionsOff    = "switch on Game Telemetry Actions in the game's options"
)

type press struct {
	actionID string
	at       time.Time
}

type waitingPress struct {
	actionID   string
	gameAction string
	name       string
	at         time.Time
}

type outcome struct {
	failed bool
	reason string
	line   string
}

var succeeded = outcome{}

func failure(reason, line string) outcome { return outcome{failed: true, reason: reason, line: line} }

type result struct {
	actionID string
	outcome
}

type worker struct {
	trigger  func(ctx context.Context, gameAction string) (pb.TriggerGameActionStatus, error)
	texts    *texts.Texts
	features []string
	faults   *faults
	queue    chan waitingPress
	failures chan result
}

func newWorker(
	trigger func(context.Context, string) (pb.TriggerGameActionStatus, error),
	t *texts.Texts, features []string, log func(string),
) *worker {
	return &worker{
		trigger:  trigger,
		texts:    t,
		features: features,
		faults:   newFaults("an action", log),
		queue:    make(chan waitingPress, maxWaitingPresses),
		failures: make(chan result),
	}
}

func (w *worker) offer(p press) outcome {
	action, known := catalog.ActionByID(p.actionID)
	if !known {
		return unknownAction(p.actionID)
	}
	name := w.texts.Actions[action.ID].Name
	if !action.IsFor(w.features) {
		return needsConfirm(name)
	}
	select {
	case w.queue <- waitingPress{action.ID, action.Game, name, p.at}:
		return succeeded
	default:
		return dropped(name)
	}
}

func (w *worker) run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case p := <-w.queue:
			o := w.handle(ctx, p)
			if !o.failed {
				continue
			}
			select {
			case w.failures <- result{p.actionID, o}:
			case <-ctx.Done():
				return
			}
		}
	}
}

func (w *worker) handle(ctx context.Context, p waitingPress) outcome {
	if time.Since(p.at) > maxPressAge {
		return dropped(p.name)
	}
	ctx, cancel := context.WithTimeout(ctx, actionLimit)
	defer cancel()
	o := failure("Error in the plugin.", noLine)
	w.faults.contain(func() {
		answer, err := w.trigger(ctx, p.gameAction)
		o = answered(p.name, answer, err)
	})
	return o
}

func unknownAction(actionID string) outcome {
	line := lineUnknownAction
	if protocol.ValidID(actionID) {
		line = fmt.Sprintf("%s %q", lineUnknownAction, actionID)
	}
	return failure("Unknown action.", line)
}

func lineAction(name, whatHappened string) string {
	return `action "` + name + `"` + whatHappened
}

func needsConfirm(name string) outcome {
	return failure("This version of Commander can't make you hold the button. Update Commander to use it.",
		lineAction(name, " wasn't sent: this version of Commander can't make you hold the button; update Commander to use it"))
}

func dropped(name string) outcome {
	return failure("The plugin couldn't handle the button press in time.",
		lineAction(name, " wasn't sent: the plugin couldn't handle the button press in time"))
}

func answered(name string, answer pb.TriggerGameActionStatus, err error) outcome {
	switch {
	case errors.Is(err, telemetry.ErrNotConnected):
		return failure("The game isn't connected.", lineAction(name, " got no response: the game isn't connected"))
	case errors.Is(err, telemetry.ErrNotListed):
		return failure("This game version doesn't offer it, or Game Telemetry Actions is off.",
			lineAction(name, " isn't available: this game version doesn't offer it, or Game Telemetry Actions is off"))
	case status.Code(err) == codes.PermissionDenied:
		return failure("Switch on Game Telemetry Actions in the game's options.", lineActionsOff)
	case err != nil:
		code := status.Code(err).String()
		return failure("Error "+code+".", lineAction(name, ": error "+code))
	case answer == pb.TriggerGameActionStatus_TRIGGER_GAME_ACTION_STATUS_OK:
		return succeeded
	}
	word := strings.TrimPrefix(answer.String(), "TRIGGER_GAME_ACTION_STATUS_")
	return failure("The game answered "+word+".", lineAction(name, ": the game answered "+word))
}

const maxActionListLines = 40

func actionListLines(offered []string) []string {
	longestPrefix := fmt.Sprintf("game actions %d/%d: ", maxActionListLines, maxActionListLines)
	list := packed(offered, protocol.MaxLogText-len(longestPrefix), maxActionListLines)
	var lines []string
	for i, names := range list {
		lines = append(lines, fmt.Sprintf("game actions %d/%d: %s", i+1, len(list), names))
	}

	isOffered := make(map[string]bool, len(offered))
	for _, name := range offered {
		isOffered[name] = true
	}
	var missing []string
	for _, a := range catalog.Actions {
		if !isOffered[a.Game] {
			missing = append(missing, a.Game)
		}
	}
	if len(missing) == 0 {
		missing = []string{"none"}
	}
	prefix := fmt.Sprintf("game actions: the game offers %d; not offered: ", len(offered))
	for _, names := range packed(missing, protocol.MaxLogText-len(prefix), len(missing)) {
		lines = append(lines, prefix+names)
	}
	return lines
}

func packed(names []string, maxLength, maxLines int) []string {
	const separator = ", "
	var lines []string
	for _, name := range names {
		last := len(lines) - 1
		switch {
		case last >= 0 && len(lines[last])+len(separator)+len(name) <= maxLength:
			lines[last] += separator + name
		case len(lines) == maxLines:
			return lines
		default:
			lines = append(lines, name)
		}
	}
	return lines
}
