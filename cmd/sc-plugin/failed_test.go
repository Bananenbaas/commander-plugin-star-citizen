package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
)

func failedLine(at, id, reason string) string {
	text, err := json.Marshal(reason)
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf(`%s {"failed":{"id":%q,"reason":%s}}`, at, id, text)
}

func (r *rig) wantsFailed(want ...string) {
	r.t.Helper()
	var found []string
	for _, l := range r.seen() {
		if strings.HasPrefix(l.raw, `{"failed":`) {
			found = append(found, fmt.Sprintf("%v %s", l.at, l.raw))
		}
	}
	r.same("failed", found, want)
}

func TestEveryPressThatFailsIsReportedOnce(t *testing.T) {
	answers := func(s pb.TriggerGameActionStatus, err error) func(*rig) {
		return func(r *rig) { r.game.AnswerTrigger(s, err) }
	}
	const (
		notOffered = "This game version doesn't offer it, or Game Telemetry Actions is off."
		notHeld    = "This version of Commander can't make you hold the button. Update Commander to use it."
	)
	for name, tt := range map[string]struct {
		prepare func(*rig)
		id      string
		took    time.Duration
		reason  string
	}{
		"not connected":     {func(r *rig) { r.game.Stop() }, "gear", 0, "The game isn't connected."},
		"not offered":       {func(r *rig) { r.game.Actions("v_lights") }, "gear", 0, notOffered},
		"actions off":       {answers(0, status.Error(codes.PermissionDenied, "secret")), "gear", 0, "Switch on Game Telemetry Actions in the game's options."},
		"an error":          {answers(0, status.Error(codes.Internal, "secret")), "gear", 0, "Error Internal."},
		"no answer in time": {func(r *rig) { r.game.HangTrigger() }, "gear", time.Second, "Error DeadlineExceeded."},
		"FAILED":            {answers(pb.TriggerGameActionStatus_TRIGGER_GAME_ACTION_STATUS_FAILED, nil), "gear", 0, "The game answered FAILED."},
		"RATE_LIMITED":      {answers(pb.TriggerGameActionStatus_TRIGGER_GAME_ACTION_STATUS_RATE_LIMITED, nil), "gear", 0, "The game answered RATE_LIMITED."},
		"needs holding":     {func(*rig) {}, "eject", 0, notHeld},
		"unknown":           {func(*rig) {}, "warp", 0, "Unknown action."},
	} {
		t.Run(name, func(t *testing.T) {
			inBubble(t, func(t *testing.T, r *rig) {
				tt.prepare(r)
				r.run()
				r.hello()
				var want []string
				before := 0
				for press := range 3 {
					at := time.Duration(20*press+20) * time.Second
					r.at(at)
					if press == 0 {
						before = len(r.logs())
					}
					r.press(tt.id)
					want = append(want, failedLine((at+tt.took).String(), tt.id, tt.reason))
				}
				r.at(90 * time.Second)
				r.wantsFailed(want...)
				if got := len(r.logs()) - before; got != 1 {
					t.Errorf("%d log lines, want 1: %q", got, r.logs())
				}
			})
		})
	}
}

func TestAnActionThatWorksIsNotReported(t *testing.T) {
	connected(t, func(t *testing.T, r *rig) {
		r.press("gear", "lights")
		r.at(time.Minute)
		r.wantsTriggered("v_toggle_landing_system", "v_lights")
		r.wantsFailed()
	})
}

func TestAnIDThatIsNotValidIsNotReported(t *testing.T) {
	connected(t, func(t *testing.T, r *rig) {
		r.press("", "no spaces", strings.Repeat("a", 65))
		r.press("gear")
		r.at(time.Minute)
		r.wantsTriggered("v_toggle_landing_system")
		r.wantsFailed()
	})
}

func TestPressesThatWaitTooLongAreReportedWithinTenSeconds(t *testing.T) {
	connected(t, func(t *testing.T, r *rig) {
		r.game.HangTrigger()
		var ids []string
		for _, a := range catalog.Actions[:20] {
			ids = append(ids, a.ID)
		}
		r.press(ids...)
		r.at(10 * time.Second)
		var reported []string
		for _, l := range r.seen() {
			if l.kind != "failed" {
				continue
			}
			reported = append(reported, l.id)
			late := `"The plugin couldn't handle the button press in time."`
			if l.id != ids[0] && !strings.Contains(l.raw, late) {
				t.Errorf("%s", l.raw)
			}
		}
		slices.Sort(ids)
		slices.Sort(reported)
		r.same("reported", reported, ids)
	})
}
