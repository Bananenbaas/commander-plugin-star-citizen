package telemetry

import (
	"context"
	"errors"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/telemetry/telemetrytest"
)

const (
	triggerOK          = pb.TriggerGameActionStatus_TRIGGER_GAME_ACTION_STATUS_OK
	triggerRateLimited = pb.TriggerGameActionStatus_TRIGGER_GAME_ACTION_STATUS_RATE_LIMITED
)

func TestTrigger(t *testing.T) {
	for _, answer := range []pb.TriggerGameActionStatus{triggerOK, triggerRateLimited, 4711} {
		t.Run(answer.String(), func(t *testing.T) {
			inBubble(t, func(t *testing.T, r *rig) {
				r.game.AnswerTrigger(answer, nil)
				r.run()
				r.at(0)
				if got, err := r.client.Trigger(t.Context(), "v_lights"); got != answer || err != nil {
					t.Errorf("got %v, %v, want %v", got, err, answer)
				}
				r.at(time.Hour)
				r.same("triggered", r.game.Triggered(), []string{"v_lights"})
				r.wantsCalls(telemetrytest.Trigger, "0s secret")
				r.wantsCalls(telemetrytest.List, "0s secret")
				for _, request := range r.game.TriggerRequests() {
					if request.HoldMs != nil {
						t.Errorf("held for %d ms", request.GetHoldMs())
					}
				}
			})
		})
	}
}

func TestTriggerOfUnlistedAction(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.run()
		for _, at := range []time.Duration{time.Second, time.Second, 10999 * time.Millisecond, 11 * time.Second, 12 * time.Second} {
			r.at(at)
			if _, err := r.client.Trigger(t.Context(), "v_vtol"); !errors.Is(err, ErrNotListed) {
				t.Errorf("at %v: got %v, want %v", at, err, ErrNotListed)
			}
		}
		r.wantsCalls(telemetrytest.List, "0s secret", "1s secret", "11s secret")
		r.same("triggered", r.game.Triggered(), nil)
		r.wants("actions", "0s v_lights v_vtol_toggle")
	})
}

func TestTriggerOfActionListedLater(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.run()
		r.at(0)
		r.game.Actions("v_vtol")
		for _, action := range []string{"v_vtol", "v_vtol"} {
			if s, err := r.client.Trigger(t.Context(), action); s != triggerOK || err != nil {
				t.Errorf("got %v, %v", s, err)
			}
		}
		r.wantsCalls(telemetrytest.List, "0s secret", "0s secret")
		r.same("triggered", r.game.Triggered(), []string{"v_vtol", "v_vtol"})
		r.at(time.Second)
		r.wants("actions", "0s v_lights v_vtol_toggle", "0s v_vtol")
	})
}

func TestTriggerEndsWithItsContext(t *testing.T) {
	for name, tt := range map[string]struct {
		action string
		sent   int
	}{
		"action hanging": {"v_lights", 1},
		"list hanging":   {"v_vtol", 0},
	} {
		t.Run(name, func(t *testing.T) {
			inBubble(t, func(t *testing.T, r *rig) {
				r.run()
				r.at(0)
				r.game.HangTrigger()
				r.game.HangList()
				ctx, cancel := context.WithTimeout(t.Context(), time.Second)
				defer cancel()
				_, err := r.client.Trigger(ctx, tt.action)
				if status.Code(err) != codes.DeadlineExceeded || time.Since(r.start) != time.Second {
					t.Errorf("got %v after %v", err, time.Since(r.start))
				}
				r.at(time.Hour)
				if got := len(r.game.Triggered()); got != tt.sent {
					t.Errorf("sent %d times, want %d", got, tt.sent)
				}
				r.wants("link", "0s Connected")
			})
		})
	}
}

func TestTriggerWithEndedContextSendsNothing(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.run()
		r.at(0)
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		for _, action := range []string{"v_lights", "v_vtol"} {
			if _, err := r.client.Trigger(ctx, action); status.Code(err) != codes.Canceled {
				t.Errorf("got %v", err)
			}
		}
		r.at(time.Minute)
		r.wantsCalls(telemetrytest.Trigger)
		r.wantsCalls(telemetrytest.List, "0s secret")
	})
}

func TestAskingTheListAgainHasItsOwnLimit(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.run()
		r.at(0)
		r.game.HangList()
		_, err := r.client.Trigger(t.Context(), "v_vtol")
		if status.Code(err) != codes.DeadlineExceeded || time.Since(r.start) != 5*time.Second {
			t.Errorf("got %v after %v", err, time.Since(r.start))
		}
	})
}

func TestTriggerWhileOfflineIsForgotten(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.game.Stop()
		r.run()
		r.at(time.Second)
		if _, err := r.client.Trigger(t.Context(), "v_lights"); !errors.Is(err, ErrNotConnected) || time.Since(r.start) != time.Second {
			t.Errorf("got %v after %v", err, time.Since(r.start))
		}
		r.game.Start()
		r.at(time.Hour)
		r.wants("link", "0s Offline", "5s Connected")
		r.same("triggered", r.game.Triggered(), nil)
	})
}

func TestTriggerWhileConnectingDoesNotWait(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.game.HangList()
		r.run()
		r.at(time.Second)
		if _, err := r.client.Trigger(t.Context(), "v_lights"); !errors.Is(err, ErrNotConnected) || time.Since(r.start) != time.Second {
			t.Errorf("got %v after %v", err, time.Since(r.start))
		}
	})
}

func TestTriggerWhileSessionEnds(t *testing.T) {
	endings := map[string]func(r *rig){
		"stream ends":    func(r *rig) { r.game.EndStream(nil) },
		"connection cut": func(r *rig) { r.game.Stop() },
		"client stops":   func(r *rig) { r.cancel() },
	}
	for name, end := range endings {
		for _, action := range []string{"v_lights", "v_vtol"} {
			t.Run(name+" "+action, func(t *testing.T) {
				inBubble(t, func(t *testing.T, r *rig) {
					r.onLink = func(l catalog.Link) {
						if l == catalog.LinkOffline {
							time.Sleep(10 * time.Second)
						}
					}
					r.run()
					r.at(0)
					r.game.HangTrigger()
					r.game.HangList()
					answer := make(chan error)
					go func() {
						_, err := r.client.Trigger(context.Background(), action)
						answer <- err
					}()
					r.at(time.Second)
					end(r)
					if err := <-answer; !errors.Is(err, ErrNotConnected) || time.Since(r.start) != time.Second {
						t.Errorf("got %v after %v", err, time.Since(r.start))
					}
				})
			})
		}
	}
}

func TestTriggerNeverOpensAConnection(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		handled := make(chan struct{})
		r.onFrame = func() { <-handled }
		r.run()
		r.at(0)
		r.game.Send(flying(1))
		r.at(0)
		r.game.Stop()
		r.game.Start()
		for range 3 {
			if _, err := r.client.Trigger(t.Context(), "v_lights"); !errors.Is(err, ErrNotConnected) {
				t.Errorf("got %v, want %v", err, ErrNotConnected)
			}
			time.Sleep(time.Second)
		}
		r.same("dials", r.dialTimes(), []string{"0s"})
		close(handled)
		r.at(time.Minute)
		r.same("dials", r.dialTimes(), []string{"0s", "8s"})
		r.same("triggered", r.game.Triggered(), nil)
	})
}

func TestTriggerAfterGoAwayEndsTheSession(t *testing.T) {
	for _, action := range []string{"v_lights", "v_vtol"} {
		t.Run(action, func(t *testing.T) {
			inBubble(t, func(t *testing.T, r *rig) {
				r.run()
				r.at(time.Second)
				go r.game.Drain()
				r.at(20 * time.Second)
				r.game.Start()
				r.wants("link", "0s Connected")
				if _, err := r.client.Trigger(t.Context(), action); !errors.Is(err, ErrNotConnected) {
					t.Errorf("got %v, want %v", err, ErrNotConnected)
				}
				r.at(time.Minute)
				r.wants("link", "0s Connected", "20s Offline", "25s Connected")
				if lines := r.of("log"); len(lines) < 2 || lines[1] != "20s disconnected from the game (Unavailable)" {
					t.Errorf("log %q", lines)
				}
				r.same("triggered", r.game.Triggered(), nil)
				if _, err := r.client.Trigger(t.Context(), "v_lights"); err != nil {
					t.Errorf("after the new connection: %v", err)
				}
			})
		})
	}
}

func TestFailedListIsNotAMissingAction(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.run()
		r.at(time.Second)
		r.game.Actions("v_vtol")
		r.game.AnswerList(status.Error(codes.ResourceExhausted, "text"))
		for _, at := range []time.Duration{time.Second, 2 * time.Second, 10 * time.Second} {
			r.at(at)
			if _, err := r.client.Trigger(t.Context(), "v_vtol"); status.Code(err) != codes.ResourceExhausted {
				t.Errorf("at %v: got %v", at, err)
			}
			r.game.AnswerList(nil)
		}
		r.at(11 * time.Second)
		if _, err := r.client.Trigger(t.Context(), "v_vtol"); err != nil {
			t.Errorf("listed now, but got %v", err)
		}
		if _, err := r.client.Trigger(t.Context(), "v_gone"); !errors.Is(err, ErrNotListed) {
			t.Errorf("got %v, want %v", err, ErrNotListed)
		}
		r.wantsCalls(telemetrytest.List, "0s secret", "1s secret", "11s secret")
	})
}

func TestPressesShareOneListRequest(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.run()
		r.at(0)
		r.game.HangList()
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		answers := make(chan error, 2)
		for range 2 {
			go func() {
				_, err := r.client.Trigger(ctx, "v_vtol")
				answers <- err
			}()
		}
		for range 2 {
			if err := <-answers; status.Code(err) != codes.DeadlineExceeded || time.Since(r.start) != time.Second {
				t.Errorf("got %v after %v", err, time.Since(r.start))
			}
		}
		r.wantsCalls(telemetrytest.List, "0s secret", "0s secret")
	})
}

func TestTriggerFromManyGoroutinesWhileSessionsEnd(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.run()
		stop, cancel := context.WithCancel(t.Context())
		var pressing sync.WaitGroup
		answered := make(chan error, 100_000)
		for _, action := range []string{"v_lights", "v_vtol_toggle", "v_vtol"} {
			pressing.Go(func() {
				for stop.Err() == nil {
					_, err := r.client.Trigger(context.Background(), action)
					answered <- err
					time.Sleep(10 * time.Millisecond)
				}
			})
		}
		for at := time.Duration(0); at <= time.Minute; at += 100 * time.Millisecond {
			time.Sleep(at - time.Since(r.start))
			switch (at / (100 * time.Millisecond)) % 3 {
			case 0:
				r.game.EndStream(nil)
			case 1:
				r.game.Stop()
			case 2:
				r.game.Start()
			}
		}
		cancel()
		pressing.Wait()
		close(answered)
		succeeded := 0
		for err := range answered {
			switch {
			case err == nil:
				succeeded++
			case !errors.Is(err, ErrNotConnected) && !errors.Is(err, ErrNotListed):
				t.Fatalf("got %v", err)
			}
		}
		if sent := len(r.game.Triggered()); sent < succeeded || succeeded == 0 {
			t.Errorf("%d answers for %d actions", succeeded, sent)
		}
	})
}

func TestTriggerKeepsTheCodeOnly(t *testing.T) {
	for _, code := range []codes.Code{codes.PermissionDenied, codes.Internal, codes.ResourceExhausted, codes.Canceled} {
		t.Run(code.String(), func(t *testing.T) {
			inBubble(t, func(t *testing.T, r *rig) {
				r.game.AnswerTrigger(0, status.Error(code, "secret"))
				r.run()
				r.at(0)
				_, err := r.client.Trigger(t.Context(), "v_lights")
				if status.Code(err) != code || strings.Contains(err.Error(), "secret") {
					t.Errorf("got %v", err)
				}
				r.same("triggered", r.game.Triggered(), []string{"v_lights"})
			})
		})
	}
}

func TestDialOnce(t *testing.T) {
	dials := 0
	dial := dialOnce(func(context.Context) (net.Conn, error) {
		dials++
		return nil, errors.New("refused")
	})
	for range 3 {
		if _, err := dial(t.Context(), ""); err == nil {
			t.Error("connected")
		}
	}
	if dials != 1 {
		t.Errorf("%d dials, want 1", dials)
	}
}

func TestUsableActions(t *testing.T) {
	long := strings.Repeat("x", 64)
	var list []*pb.TriggerableAction
	for _, name := range []string{"v_lights", "", "a b", "é", "a\nb", "v_lights\n", long, long + "x", "V-1", "A_9"} {
		list = append(list, &pb.TriggerableAction{ActionName: name})
	}
	r := rig{t: t}
	r.same("names", usableActions(append(list, nil)), []string{"v_lights", long, "A_9"})
}

func TestTriggerFailure(t *testing.T) {
	refused := status.Error(codes.PermissionDenied, "text from outside")
	for _, tt := range []struct {
		name         string
		err          error
		sessionEnded bool
		want         string
	}{
		{"answered", nil, false, "<nil>"},
		{"answered as the session ended", nil, true, "<nil>"},
		{"not listed", ErrNotListed, false, ErrNotListed.Error()},
		{"refused", refused, false, "rpc error: code = PermissionDenied desc = PermissionDenied"},
		{"session ended", refused, true, ErrNotConnected.Error()},
		{"connection lost", status.Error(codes.Unavailable, "EOF"), false, ErrNotConnected.Error()},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := "<nil>"
			if err := triggerFailure(tt.err, tt.sessionEnded); err != nil {
				got = err.Error()
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
