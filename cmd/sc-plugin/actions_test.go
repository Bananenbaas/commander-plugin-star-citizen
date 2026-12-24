package main

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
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
		}, func(line string) { logged = append(logged, line) })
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
		wantsMatches(t, logged, `fault in an action: \*errors\.errorString at cmd/sc-plugin\.TestPanicInAnActionIsContained\.[\w.]+:\d+`)
	})
}

func TestOnlyAValidActionIDIsRepeatedInTheLog(t *testing.T) {
	w := newWorker(nil, nil)
	for _, tt := range []struct{ name, id, want string }{
		{"valid", "self_destruct", `unknown action "self_destruct"`},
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
