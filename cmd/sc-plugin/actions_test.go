package main

import (
	"context"
	"errors"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/frametest"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/outbox"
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
		defer cancel()
		go w.run(ctx)
		for _, id := range []string{"gear", "gear", "lights"} {
			if line := w.offer(press{id, time.Now()}); line != noLine {
				t.Error(line)
			}
		}
		synctest.Wait()
		if want := []string{"v_toggle_landing_system", "v_toggle_landing_system", "v_lights"}; !slices.Equal(sent, want) {
			t.Errorf("sent %q", sent)
		}
		if want := []string{"fault in an action: *errors.errorString"}; !slices.Equal(logged, want) {
			t.Errorf("logged %q", logged)
		}
	})
}

func TestPanicOfAFrameThatIsLookedAtAgainIsContained(t *testing.T) {
	var logged []string
	l := &loop{
		box:    outbox.New(nil),
		faults: newFaults("a frame", func(line string) { logged = append(logged, line) }),
	}
	l.showFrame(frametest.Pilot())
	l.tick()
	l.tick()
	if want := []string{"fault in a frame: runtime.errorString"}; !slices.Equal(logged, want) {
		t.Errorf("logged %q, want %q", logged, want)
	}
}
