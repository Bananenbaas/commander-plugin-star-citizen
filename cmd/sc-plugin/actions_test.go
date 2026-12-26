package main

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Bananenbaas/commander-plugins/protocol"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/telemetry"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/texts"
)

const answeredOK = pb.TriggerGameActionStatus_TRIGGER_GAME_ACTION_STATUS_OK

func TestPanicInAnActionIsContained(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var sent, logged []string
		w := newWorker(func(_ context.Context, gameAction string) (pb.TriggerGameActionStatus, error) {
			if sent = append(sent, gameAction); len(sent) <= 2 {
				panic(errors.New("secret text"))
			}
			return answeredOK, nil
		}, texts.English(), nil, func(line string) { logged = append(logged, line) })
		ctx, cancel := context.WithCancel(t.Context())
		ended := make(chan struct{})
		go func() {
			w.run(ctx)
			close(ended)
		}()
		for _, id := range []string{"gear", "gear", "lights"} {
			if line := w.offer(press{id, time.Now()}); line != noLine {
				t.Error(line)
			}
		}
		synctest.Wait()
		cancel()
		<-ended
		if want := []string{"v_toggle_landing_system", "v_toggle_landing_system", "v_lights"}; !slices.Equal(sent, want) {
			t.Errorf("sent %q", sent)
		}
		wantsMatches(t, logged, `error in an action: \*errors\.errorString at cmd/sc-plugin\.TestPanicInAnActionIsContained\.[\w.]+:\d+`)
	})
}

func TestOnlyAValidActionIDIsRepeatedInTheLog(t *testing.T) {
	w := newWorker(nil, texts.English(), nil, nil)
	for _, tt := range []struct{ name, id, want string }{
		{"valid", "warp", `unknown action "warp"`},
		{"longest", strings.Repeat("a", 64), `unknown action "` + strings.Repeat("a", 64) + `"`},
		{"too long", strings.Repeat("a", 65), "unknown action"},
		{"huge", strings.Repeat("a", 60000), "unknown action"},
		{"other characters", "gear\n{}", "unknown action"},
		{"empty", "", "unknown action"},
	} {
		if line := w.offer(press{tt.id, time.Now()}); line != tt.want {
			t.Errorf("%s: %.80q", tt.name, line)
		}
	}
}

func TestDangerousActionNeedsACommanderThatCanConfirm(t *testing.T) {
	const refused = `1s action "Self-destruct" wasn't sent: this version of Commander can't make you hold the button; update Commander to use it`
	for name, tt := range map[string]struct {
		features     []string
		sent, logged []string
	}{
		"no features":     {nil, []string{"v_jettison_volatile_cargo"}, []string{refused}},
		"another feature": {[]string{"other"}, []string{"v_jettison_volatile_cargo"}, []string{refused}},
		"not a real name": {[]string{"Confirm", "confirm "}, []string{"v_jettison_volatile_cargo"}, []string{refused}},
		"confirm":         {[]string{"confirm"}, []string{"v_self_destruct", "v_self_destruct", "v_jettison_volatile_cargo"}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			inBubble(t, func(t *testing.T, r *rig) {
				r.features = tt.features
				r.run()
				r.hello()
				r.at(time.Second)
				r.press("self_destruct", "self_destruct", "jettison")
				r.at(2 * time.Second)
				r.wantsTriggered(tt.sent...)
				r.wantsLogsAfterConnecting(tt.logged...)
				if offered := strings.Contains(r.seen()[0].raw, `"self_destruct"`); offered != (tt.sent[0] == "v_self_destruct") {
					t.Errorf("offered: %v", offered)
				}
			})
		})
	}
}

func TestLinesAboutActionsFitInTheLog(t *testing.T) {
	longest := strings.Repeat("W", protocol.MaxText)
	lines := []string{
		lineNeedsConfirm(longest), lineDropped(longest),
		lineAnswer(longest, 0, telemetry.ErrNotConnected), lineAnswer(longest, 0, telemetry.ErrNotListed),
	}
	for code := range codes.Unauthenticated + 1 {
		lines = append(lines, lineAnswer(longest, 0, status.Error(code, "text")))
	}
	for answer := range pb.TriggerGameActionStatus_name {
		lines = append(lines, lineAnswer(longest, pb.TriggerGameActionStatus(answer), nil))
	}
	for _, line := range lines {
		if len(line) > protocol.MaxLogText {
			t.Errorf("%d characters: %q", len(line), line)
		}
	}
}

func TestTheHelloOffersDangerousActionsOnlyToACommanderThatCanConfirm(t *testing.T) {
	for name, tt := range map[string]struct {
		features []string
		actions  int
	}{
		"no features":     {nil, 190},
		"another feature": {[]string{"other"}, 190},
		"confirm":         {[]string{"other", "confirm"}, 193},
	} {
		t.Run(name, func(t *testing.T) {
			inBubble(t, func(t *testing.T, r *rig) {
				r.features = tt.features
				r.run()
				r.hello()
				r.at(time.Second)
				first := r.seen()[0]
				var sent struct{ Hello protocol.Hello }
				if err := json.Unmarshal([]byte(first.raw), &sent); err != nil {
					t.Fatal(err)
				}
				confirmed := 0
				for _, a := range sent.Hello.Actions {
					if a.Confirm {
						confirmed++
					}
				}
				if len(sent.Hello.Actions) != tt.actions || confirmed != tt.actions-190 {
					t.Errorf("%d actions, %d of them to be confirmed", len(sent.Hello.Actions), confirmed)
				}
			})
		})
	}
}

func TestOnlyTheFirstHelloSaysWhatCommanderCanDo(t *testing.T) {
	connected(t, func(t *testing.T, r *rig) {
		r.writes(helloWith("confirm"))
		r.press("eject")
		r.at(2 * time.Second)
		r.wantsTriggered()
	})
}
