package telemetry

import (
	"context"
	"errors"
	"fmt"
	"net"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/frametest"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/passphrase"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/telemetry/telemetrytest"
)

func TestSession(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.game.Actions("v_lights", "not a name", "v_vtol_toggle", strings.Repeat("x", 65), "")
		r.run()
		r.at(0)
		for n := range uint64(3) {
			r.game.Send(flying(n + 1))
		}
		r.at(0)
		r.same("callbacks", r.of("look", "actions", "link", "log", "frame"), []string{
			"0s look",
			"0s actions v_lights v_vtol_toggle",
			"0s link Connected",
			"0s log " + connectedByFile,
			"0s frame 1",
			"0s frame 2",
			"0s frame 3",
		})
		var calls []string
		for _, c := range r.game.Calls() {
			calls = append(calls, c.Method+" "+c.Passphrase)
		}
		r.same("calls", calls, []string{telemetrytest.List + " secret", telemetrytest.Stream + " secret"})
	})
}

func TestSilentMenuStaysConnected(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.run()
		r.at(time.Hour)
		r.wantsCalls(telemetrytest.List, "0s secret")
		r.wantsCalls(telemetrytest.Stream, "0s secret")
		r.wants("link", "0s Connected")
		r.wants("log", "0s "+connectedByFile)
		if _, err := r.client.Trigger(t.Context(), "v_lights"); err != nil {
			t.Error(err)
		}
	})
}

func TestStillPictureIsStaleLater(t *testing.T) {
	paused := flying(2)
	paused.Game.MenuOpen = true
	for name, tt := range map[string]struct {
		last  *pb.TelemetryStreamResponse
		links []string
	}{
		"menu open": {paused, []string{"0s Connected", "34s Stale", "1h0m0s Connected"}},
		"loading":   {frametest.Seq(frametest.Loading(), 2), []string{"0s Connected", "5m4s Stale", "1h0m0s Connected"}},
		"main menu": {inMenu(2), []string{"0s Connected"}},
	} {
		t.Run(name, func(t *testing.T) {
			inBubble(t, func(t *testing.T, r *rig) {
				r.run()
				r.at(0)
				r.game.Send(flying(1))
				r.at(4 * time.Second)
				r.game.Send(tt.last)
				r.at(time.Hour)
				r.game.Send(inMenu(3))
				r.at(2 * time.Hour)
				r.wants("frame", "0s 1", "4s 2", "1h0m0s 3")
				r.wants("link", tt.links...)
			})
		})
	}
}

const hint = "the game is running but not responding to the plugin: if it has finished loading, switch on Game Telemetry in the game's options"

func TestHintEndsWhenTheGameCloses(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.game.Stop()
		r.offers(fromProfile("secret"))
		r.run()
		r.at(4 * time.Minute)
		r.answersLooksWith(nil, errors.New("no game"))
		r.at(10*time.Minute - time.Millisecond)
		r.offers(fromProfile("secret"))
		r.at(time.Hour)
		r.wants("log", "0s waiting for the game (Unavailable)", "2m0s "+hint, "4m5s waiting for the game", "12m0s "+hint)
		r.wants("link", "0s Offline")
	})
}

func TestGameThatRunsWithoutAnsweringGetsAHint(t *testing.T) {
	for name, tt := range map[string]struct {
		candidate passphrase.Candidate
		lines     []string
	}{
		"profile, so the game runs":    {fromProfile("secret"), []string{"0s waiting for the game (Unavailable)", "2m0s " + hint}},
		"file, so the game may be off": {fromFile("secret"), []string{"0s waiting for the game (Unavailable)"}},
	} {
		t.Run(name, func(t *testing.T) {
			inBubble(t, func(t *testing.T, r *rig) {
				r.game.Stop()
				r.offers(tt.candidate)
				r.run()
				r.at(time.Hour)
				r.wants("log", tt.lines...)
				r.wants("link", "0s Offline")
			})
		})
	}
}

func TestEveryGameStartGetsTheTimeToAnswer(t *testing.T) {
	noGame := func(r *rig) { r.answersLooksWith(nil, passphrase.ErrNoPassphrase) }
	session := func(r *rig) {
		r.game.Start()
		r.at(116 * time.Second)
		r.game.Stop()
	}
	refusal := func(r *rig) {
		r.game.AnswerList(status.Error(codes.ResourceExhausted, "text"))
		session(r)
	}
	for name, between := range map[string]func(r *rig){"game off": noGame, "a session": session, "a refusal": refusal} {
		t.Run(name, func(t *testing.T) {
			inBubble(t, func(t *testing.T, r *rig) {
				r.game.Stop()
				r.offers(fromProfile("secret"))
				r.run()
				r.at(111 * time.Second)
				between(r)
				r.at(118 * time.Second)
				r.offers(fromProfile("secret"))
				r.at(200 * time.Second)
				for _, line := range r.of("log") {
					if strings.Contains(line, "not responding") {
						t.Errorf("%q, although the game started again", line)
					}
				}
			})
		})
	}
}

func TestRefusedActionListStillGivesTelemetry(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.game.AnswerList(status.Error(codes.PermissionDenied, "text"))
		r.run()
		r.at(0)
		r.game.Send(flying(1))
		r.at(time.Second)
		if _, err := r.client.Trigger(t.Context(), "v_lights"); status.Code(err) != codes.PermissionDenied {
			t.Errorf("got %v", err)
		}
		r.at(2 * time.Second)
		r.wants("link", "0s Connected")
		r.wants("frame", "0s 1")
		r.wants("actions", "0s")
	})
}

func TestStaleAndBack(t *testing.T) {
	for name, sameFrameAgain := range map[string]bool{"silence": false, "the same sequence": true} {
		t.Run(name, func(t *testing.T) {
			inBubble(t, func(t *testing.T, r *rig) {
				r.run()
				r.at(time.Second)
				r.game.Send(flying(1))
				for s := 2 * time.Second; s < time.Minute; s += time.Second {
					r.at(s)
					if sameFrameAgain {
						r.game.Send(flying(1))
					}
				}
				r.at(time.Minute)
				r.game.Send(flying(2))
				r.at(2 * time.Minute)
				r.same("callbacks", r.of("link", "frame"), []string{
					"0s link Connected",
					"1s frame 1",
					"6s link Stale",
					"1m0s link Connected",
					"1m0s frame 2",
					"1m5s link Stale",
				})
				r.wants("log",
					"0s "+connectedByFile,
					"6s no new data from the game",
					"1m0s receiving data from the game again",
					"1m6s no new data from the game",
				)
				r.wantsCalls(telemetrytest.Stream, "0s secret")
			})
		})
	}
}

func TestStaleThenMenuIsConnected(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.run()
		r.at(0)
		r.game.Send(flying(1))
		r.at(10 * time.Second)
		r.game.Send(inMenu(2))
		r.at(time.Hour)
		r.wants("link", "0s Connected", "5s Stale", "10s Connected")
	})
}

func TestStaleThenEnd(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.run()
		r.at(0)
		r.game.Send(flying(1))
		r.at(6 * time.Second)
		r.game.Stop()
		r.at(time.Minute)
		r.wants("link", "0s Connected", "5s Stale", "6s Offline")
	})
}

func TestSlowFrameHandlingIsNotStale(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.onFrame = func() { time.Sleep(6 * time.Second) }
		r.run()
		r.at(0)
		for n := range uint64(20) {
			r.game.Send(flying(n + 1))
		}
		r.at(time.Hour)
		if got := len(r.of("frame")); got != 20 {
			t.Errorf("%d frames, want 20", got)
		}
		r.wants("link", "0s Connected", "2m5s Stale")
	})
}

func TestSequenceRestartsAfterReconnect(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.run()
		r.at(0)
		r.game.Send(inMenu(900))
		r.game.Send(inMenu(900))
		r.game.EndStream(nil)
		r.at(5 * time.Second)
		r.game.Send(inMenu(900))
		r.game.Send(inMenu(1))
		r.game.EndStream(nil)
		r.at(10 * time.Second)
		r.game.Send(inMenu(0))
		r.at(10 * time.Second)
		r.wants("frame", "0s 900", "5s 900", "5s 1", "10s 0")
	})
}

func TestFrameWithoutHeaderIsDelivered(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		noHeader := flying(0)
		noHeader.Header = nil
		r.run()
		for s := range time.Duration(20) {
			r.at(s * time.Second)
			r.game.Send(noHeader)
		}
		r.at(19 * time.Second)
		if got := len(r.of("frame")); got != 20 {
			t.Errorf("%d frames, want 20", got)
		}
		r.wants("link", "0s Connected")
	})
}

func TestRefusedIsNeverConnected(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.game.Accept("another")
		r.run()
		r.at(43 * time.Second)
		r.wantsCalls(telemetrytest.List, "0s secret", "11s secret", "22s secret", "33s secret")
		r.wantsCalls(telemetrytest.Stream)
		r.wants("link", "1s WrongPassphrase")
		r.wants("log", "1s wrong passphrase: the game rejected every passphrase the plugin found; "+
			`copy the right one from the game's options into data\passphrase.txt`)
		r.wants("forget", "1s", "12s", "23s", "34s")
		r.wants("look", "0s", "1s", "11s", "12s", "22s", "23s", "33s", "34s")
	})
}

func TestRefusedFileFallsBackToProfile(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.game.Accept("new")
		r.offers(fromFile("old"), fromProfile("new"))
		r.run()
		r.at(time.Minute)
		r.wantsCalls(telemetrytest.List, "0s old", "1s new")
		r.wants("link", "1s Connected")
		r.wants("log", "1s the game rejected the passphrase in passphrase.txt; using the one from the game's settings files", "1s "+connectedByProfile)
		r.wants("forget")
	})
}

func TestGameThatStopsAfterFallbackIsOffline(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.game.Accept("new")
		r.offers(fromFile("old"), fromProfile("new"))
		r.run()
		r.at(time.Minute)
		r.offers(fromFile("old"))
		r.game.Stop()
		r.at(time.Hour)
		r.wants("link", "1s Connected", "1m0s Offline")
		r.wants("forget")
	})
}

func TestRegenerate(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.game.Accept("old")
		r.offers(fromProfile("old"))
		r.run()
		r.at(time.Minute)
		r.game.Accept("new")
		r.offers(fromProfile("old"), fromProfile("new"))
		r.game.EndStream(status.Error(codes.Unauthenticated, "made new"))
		r.at(2 * time.Minute)
		r.wantsCalls(telemetrytest.List, "0s old", "1m1s new")
		r.wants("link", "0s Connected", "1m0s Offline", "1m1s Connected")
		r.wants("log",
			"0s "+connectedByProfile,
			"1m0s disconnected from the game (Unauthenticated)",
			"1m1s "+connectedByProfile)
	})
}

func TestStreamThatIsAlwaysRefused(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.run()
		for _, at := range []time.Duration{0, 11 * time.Second, 22 * time.Second} {
			r.at(at)
			r.game.EndStream(status.Error(codes.Unauthenticated, "made new"))
		}
		r.at(32 * time.Second)
		r.wantsCalls(telemetrytest.List, "0s secret", "11s secret", "22s secret")
		r.wants("link",
			"0s Connected", "0s Offline", "1s WrongPassphrase",
			"11s Connected", "11s Offline", "12s WrongPassphrase",
			"22s Connected", "22s Offline", "23s WrongPassphrase")
	})
}

func TestNoCandidates(t *testing.T) {
	tests := []struct {
		name  string
		err   error
		links []string
		logs  []string
	}{
		{"the game does not run", passphrase.ErrNoGame,
			[]string{"0s Offline"},
			[]string{"0s waiting for the game"}},
		{"none found", passphrase.ErrNoPassphrase,
			[]string{"0s Offline", "5s NoPassphrase"},
			[]string{"5s no passphrase found: switch on Game Telemetry in the game's options"}},
		{"no game folder", passphrase.ErrNoGameFolder,
			[]string{"0s Offline", "5s NoPassphrase"},
			[]string{`5s no passphrase found: switch on Game Telemetry in the game's options, or put the passphrase in data\passphrase.txt`}},
		{"no reason", nil,
			[]string{"0s Offline"},
			[]string{"0s waiting for the game"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inBubble(t, func(t *testing.T, r *rig) {
				r.answersLooksWith(nil, tt.err)
				r.run()
				r.at(time.Hour)
				r.wants("link", tt.links...)
				r.wants("log", tt.logs...)
				var every5s []string
				for at := time.Duration(0); at <= time.Hour; at += 5 * time.Second {
					every5s = append(every5s, at.String())
				}
				r.wants("look", every5s...)
				if calls := len(r.game.Calls()); calls != 0 || len(r.dialTimes()) != 0 {
					t.Errorf("%d calls and %d dials without a passphrase", calls, len(r.dialTimes()))
				}
			})
		})
	}
}

func TestOneEmptyLookIsNotYetNoPassphrase(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.game.Stop()
		for minute := range time.Duration(10) {
			start := minute * time.Minute
			r.answersLooksWith(nil, passphrase.ErrNoPassphrase)
			if minute == 0 {
				r.run()
			}
			r.at(start)
			r.offers(fromProfile("secret"))
			r.at(start + 55*time.Second)
		}
		r.wants("link", "0s Offline")
	})
}

func TestUnavailableWithServerUp(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.game.AnswerList(status.Error(codes.Unavailable, "no passphrase"))
		r.run()
		r.at(14 * time.Second)
		r.wantsCalls(telemetrytest.List, "0s secret", "5s secret", "10s secret")
		r.wants("link", "0s NoPassphrase")
		r.wants("log", "0s the game has no passphrase yet: switch on Game Telemetry in the game's options")
	})
}

func TestOfflineIsQuiet(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.game.Stop()
		r.run()
		r.at(time.Hour)
		if dials := len(r.dialTimes()); dials < 718 || dials > 722 {
			t.Errorf("%d dials in an hour, want 720 ± 2", dials)
		}
		r.wants("link", "0s Offline")
		r.wants("log", "0s waiting for the game (Unavailable)")
		r.at(time.Hour + time.Millisecond)
		r.game.Start()
		r.at(time.Hour + 5*time.Second)
		r.wants("link", "0s Offline", "1h0m5s Connected")
	})
}

func TestEveryEndingWaits(t *testing.T) {
	endings := map[string]func(r *rig){
		"clean end": func(r *rig) { r.game.EndStream(nil) },
		"connection cut": func(r *rig) {
			r.game.Stop()
			r.game.Start()
		},
	}
	for _, code := range []codes.Code{
		codes.Internal, codes.Canceled, codes.Unknown, codes.PermissionDenied, codes.Unimplemented,
		codes.ResourceExhausted, codes.Unavailable, codes.DeadlineExceeded, codes.Code(4711),
	} {
		endings[code.String()] = func(r *rig) { r.game.EndStream(status.Error(code, "text")) }
	}
	for name, end := range endings {
		t.Run(name, func(t *testing.T) {
			inBubble(t, func(t *testing.T, r *rig) {
				r.run()
				var every5s []string
				for at := time.Duration(0); at <= time.Minute; at += 5 * time.Second {
					every5s = append(every5s, at.String()+" secret")
					r.at(at)
					end(r)
					r.at(at)
				}
				r.wantsCalls(telemetrytest.List, every5s...)
				r.wantsCalls(telemetrytest.Stream, every5s...)
				if links := r.of("link"); len(links) != 26 || !strings.HasSuffix(links[25], "Offline") {
					t.Errorf("links %q, want Connected and Offline 13 times", links)
				}
				if lines := r.of("log"); len(lines) != 4 {
					t.Errorf("log %q, want 4 lines", lines)
				}
			})
		})
	}
}

func TestLastLineBecomesTrueAgain(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		cut := func() {
			r.game.Stop()
			r.game.Start()
		}
		r.run()
		r.at(50 * time.Second)
		cut()
		r.at(58 * time.Second)
		cut()
		r.at(100 * time.Second)
		r.game.Stop()
		r.at(time.Hour)
		r.same("callbacks", r.of("link", "log"), []string{
			"0s link Connected",
			"0s log " + connectedByFile,
			"50s link Offline",
			"50s log disconnected from the game (Unavailable)",
			"55s link Connected",
			"58s link Offline",
			"1m3s link Connected",
			"1m3s log " + connectedByFile,
			"1m40s link Offline",
			"1m50s log disconnected from the game (Unavailable)",
		})
	})
}

func TestBlipWithinTheFirstMinute(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.run()
		r.at(10 * time.Second)
		r.game.EndStream(nil)
		r.at(time.Hour)
		r.wants("link", "0s Connected", "10s Offline", "15s Connected")
		r.wants("log",
			"0s "+connectedByFile,
			"10s disconnected from the game (stream ended)",
			"1m0s "+connectedByFile)
	})
}

func TestTrueLastLineIsNotRepeated(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.run()
		r.at(10 * time.Second)
		r.game.EndStream(nil)
		r.at(20 * time.Second)
		r.game.EndStream(nil)
		r.at(20 * time.Second)
		r.game.Stop()
		r.at(time.Hour)
		r.wants("link", "0s Connected", "10s Offline", "15s Connected", "20s Offline")
		r.wants("log", "0s "+connectedByFile, "10s disconnected from the game (stream ended)")
	})
}

func TestNewReasonOfTheSameLinkIsLogged(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.answersLooksWith(nil, passphrase.ErrNoGame)
		r.run()
		r.at(11 * time.Second)
		r.offers(fromProfile("secret"))
		for at := 15 * time.Second; at < 10*time.Minute; at += 10 * time.Second {
			r.game.AnswerList(status.Error(codes.Unimplemented, "text"))
			r.at(at)
			r.game.AnswerList(status.Error(codes.Internal, "text"))
			r.at(at + 5*time.Second)
		}
		r.wants("link", "0s Offline")
		r.wants("log",
			"0s waiting for the game",
			"15s waiting for the game (Unimplemented)",
			"20s waiting for the game (Internal)")
	})
}

func TestNormalEndIsOneLine(t *testing.T) {
	for name, nextLook := range map[string]error{"file": nil, "profile": passphrase.ErrNoGame} {
		t.Run(name, func(t *testing.T) {
			inBubble(t, func(t *testing.T, r *rig) {
				r.run()
				r.at(2 * time.Minute)
				if nextLook != nil {
					r.answersLooksWith(nil, nextLook)
				}
				r.game.Stop()
				r.at(time.Hour)
				r.wants("log", "0s "+connectedByFile, "2m0s disconnected from the game (Unavailable)")
			})
		})
	}
}

func TestOfflineAfterAnUncertainLookIsLogged(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.answersLooksWith(nil, passphrase.ErrNoPassphrase)
		r.run()
		r.at(time.Second)
		r.answersLooksWith(nil, passphrase.ErrNoGame)
		r.at(time.Hour)
		r.wants("link", "0s Offline")
		r.wants("log", "5s waiting for the game")
	})
}

func TestExhaustedListKeepsLink(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.game.Accept("another")
		r.run()
		r.at(3 * time.Second)
		r.game.AnswerList(status.Error(codes.ResourceExhausted, "too many"))
		r.at(71 * time.Second)
		calls := r.calls(telemetrytest.List)
		if len(calls) != 32 || calls[1] != "11s secret" || calls[2] != "13s secret" {
			t.Errorf("list calls %q, want one every 2 s from 11 s on", calls)
		}
		r.wants("link", "1s WrongPassphrase")
	})
}

func TestExhaustedListKeepsRound(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.game.Accept("new")
		r.offers(fromFile("old"), fromProfile("new"))
		r.run()
		r.at(0)
		r.game.AnswerList(status.Error(codes.ResourceExhausted, "too many"))
		r.at(time.Second)
		r.game.AnswerList(nil)
		r.at(time.Minute)
		r.wantsCalls(telemetrytest.List, "0s old", "1s new", "3s new")
		r.wants("link", "3s Connected")
	})
}

func TestListHangs(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.game.HangList()
		r.run()
		r.at(4 * time.Second)
		r.wants("link")
		r.at(9 * time.Second)
		r.wants("link", "5s Offline")
		r.wants("log", "5s waiting for the game (DeadlineExceeded)")
		r.game.AnswerList(nil)
		r.at(10 * time.Second)
		r.wantsCalls(telemetrytest.List, "0s secret", "10s secret")
		r.wants("link", "5s Offline", "10s Connected")
	})
}

func TestHugeFrame(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		huge := flying(1)
		huge.Vehicle.State.Name = strings.Repeat("x", 2<<20)
		r.run()
		r.at(0)
		r.game.Send(huge)
		r.at(5 * time.Second)
		r.game.Send(flying(1))
		r.at(5 * time.Second)
		r.wants("frame", "5s 1")
		r.wants("link", "0s Connected", "0s Offline", "5s Connected")
	})
}

func TestAnotherProgramOnThePort(t *testing.T) {
	programs := map[string]struct {
		talk func(net.Conn)
		link string
	}{
		"says nothing": {func(c net.Conn) {}, "5s Offline"},
		"reads only": {func(c net.Conn) {
			for buffer := make([]byte, 4096); ; {
				if _, err := c.Read(buffer); err != nil {
					return
				}
			}
		}, "5s Offline"},
		"hangs up": {func(c net.Conn) { c.Close() }, "0s Offline"},
		"speaks HTTP/1.1": {func(c net.Conn) {
			c.Read(make([]byte, 4096))
			fmt.Fprint(c, "HTTP/1.1 400 Bad Request\r\nContent-Length: 0\r\n\r\n")
			c.Close()
		}, "0s Offline"},
	}
	for name, program := range programs {
		t.Run(name, func(t *testing.T) {
			inBubble(t, func(t *testing.T, r *rig) {
				var theirs []net.Conn
				r.options.Dial = r.dial(func(context.Context) (net.Conn, error) {
					ours, other := net.Pipe()
					r.mu.Lock()
					theirs = append(theirs, other)
					r.mu.Unlock()
					go program.talk(other)
					return ours, nil
				})
				r.run()
				r.at(time.Minute)
				r.wants("link", program.link)
				if n := len(r.dialTimes()); n < 6 || n > 13 {
					t.Errorf("%d dials in a minute", n)
				}
				r.finish()
				r.mu.Lock()
				defer r.mu.Unlock()
				for _, conn := range theirs {
					conn.Close()
				}
			})
		})
	}
}

func TestLateServerIsNoticed(t *testing.T) {
	for _, late := range []time.Duration{time.Millisecond, 2500 * time.Millisecond, 4999 * time.Millisecond} {
		t.Run(late.String(), func(t *testing.T) {
			inBubble(t, func(t *testing.T, r *rig) {
				r.game.Stop()
				r.run()
				r.at(late)
				r.game.Start()
				r.at(late + 5*time.Second)
				r.wants("link", "0s Offline", "5s Connected")
			})
		})
	}
}

func TestErrorTextIsNotLogged(t *testing.T) {
	for code := codes.Code(1); code <= codes.Unauthenticated+1; code++ {
		t.Run(code.String(), func(t *testing.T) {
			inBubble(t, func(t *testing.T, r *rig) {
				outside := status.Error(code, "Bearer secret from outside")
				r.game.AnswerTrigger(0, outside)
				r.run()
				r.at(0)
				_, err := r.client.Trigger(t.Context(), "v_lights")
				if err == nil || strings.Contains(fmt.Sprintf("%v %+v %#v", err, err, err), "secret") {
					t.Error("the action did not fail, or its error shows the text from outside")
				}
				r.game.EndStream(outside)
				r.game.AnswerList(outside)
				r.at(time.Minute)
				lines := r.of("log")
				if len(lines) < 2 || strings.Contains(strings.Join(lines, " "), "secret") ||
					strings.Contains(strings.Join(lines, " "), "outside") {
					t.Errorf("log %q", lines)
				}
			})
		})
	}
}

func TestEndOfSessionIsReportedFirst(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		triggerDuring := make(map[catalog.Link]error)
		r.onLink = func(l catalog.Link) {
			_, triggerDuring[l] = r.client.Trigger(t.Context(), "v_lights")
		}
		r.run()
		r.at(time.Second)
		r.game.EndStream(nil)
		r.at(time.Second)
		if err := triggerDuring[catalog.LinkConnected]; err != nil {
			t.Errorf("Trigger while the connection is reported: %v", err)
		}
		if err := triggerDuring[catalog.LinkOffline]; !errors.Is(err, ErrNotConnected) {
			t.Errorf("Trigger while the end is reported: %v, want %v", err, ErrNotConnected)
		}
		r.same("callbacks", r.of("link", "log", "look"), []string{
			"0s look",
			"0s link Connected",
			"0s log " + connectedByFile,
			"1s link Offline",
			"1s log disconnected from the game (stream ended)",
		})
	})
}

func TestRunEnds(t *testing.T) {
	never := func(r *rig) func(context.Context) (net.Conn, error) {
		return r.dial(func(ctx context.Context) (net.Conn, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		})
	}
	tests := map[string]func(r *rig){
		"offline":           func(r *rig) { r.game.Stop() },
		"dialing":           func(r *rig) { r.options.Dial = never(r) },
		"no game":           func(r *rig) { r.answersLooksWith(nil, passphrase.ErrNoGame) },
		"refused":           func(r *rig) { r.game.Accept("another") },
		"list call hanging": func(r *rig) { r.game.HangList() },
		"connected":         func(r *rig) {},
		"frame hand-over": func(r *rig) {
			r.onFrame = func() { <-r.running.Done() }
		},
		"link hand-over": func(r *rig) {
			r.onLink = func(catalog.Link) { <-r.running.Done() }
		},
	}
	for name, prepare := range tests {
		t.Run(name, func(t *testing.T) {
			inBubble(t, func(t *testing.T, r *rig) {
				prepare(r)
				r.run()
				r.at(0)
				r.game.Send(flying(1))
				r.game.Send(flying(2))
				r.at(500 * time.Millisecond)
				before := r.of("link", "log")
				r.cancel()
				<-r.ended
				if took := time.Since(r.start) - 500*time.Millisecond; took != 0 {
					t.Errorf("Run ended after %v", took)
				}
				r.same("links and log lines", r.of("link", "log"), before)
				if _, err := r.client.Trigger(t.Context(), "v_lights"); !errors.Is(err, ErrNotConnected) {
					t.Errorf("Trigger after the end: %v", err)
				}
			})
		})
	}
}

func TestRunEndsWhileLookingHangs(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		driveIsBack := make(chan struct{})
		looks := 0
		r.options.Candidates = func() ([]passphrase.Candidate, error) {
			looks++
			<-driveIsBack
			return nil, passphrase.ErrNoGame
		}
		r.run()
		r.at(time.Hour)
		r.cancel()
		<-r.ended
		if looks != 1 || time.Since(r.start) != time.Hour {
			t.Errorf("%d looks, ended after %v", looks, time.Since(r.start))
		}
		r.wants("link")
		close(driveIsBack)
	})
}

func TestPanicInCallbackEndsRun(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.options.OnFrame = func(*pb.TelemetryStreamResponse) { panic("cannot handle this") }
		client := New(r.options)
		ended := make(chan any)
		go func() {
			defer func() { ended <- recover() }()
			client.Run(t.Context())
		}()
		r.at(0)
		r.game.Send(flying(1))
		if got := <-ended; got != "cannot handle this" {
			t.Errorf("recovered %v", got)
		}
		r.game.Close()
	})
}

type slowToEnd struct {
	pb.GameTelemetryServiceClient
	grpc.ServerStreamingClient[pb.TelemetryStreamResponse]
	ctx   context.Context
	ended atomic.Bool
}

func (s *slowToEnd) TelemetryStream(ctx context.Context, _ *pb.TelemetryStreamRequest, _ ...grpc.CallOption) (grpc.ServerStreamingClient[pb.TelemetryStreamResponse], error) {
	s.ctx = ctx
	return s, nil
}

func (s *slowToEnd) Recv() (*pb.TelemetryStreamResponse, error) {
	<-s.ctx.Done()
	time.Sleep(time.Second)
	s.ended.Store(true)
	return nil, s.ctx.Err()
}

func TestStreamWaitsForItsReceiver(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		time.AfterFunc(time.Minute, cancel)
		game := new(slowToEnd)
		l := &loop{Options: Options{Waits: DefaultWaits}, report: newReporter(ctx, nil, nil)}
		l.stream(ctx, game, nil)
		if !game.ended.Load() {
			t.Error("stream returned while its receiver still ran")
		}
	})
}

func TestMissingWaitsAreTheDefault(t *testing.T) {
	if got := New(Options{}).options.Waits; got != DefaultWaits {
		t.Errorf("got %+v, want %+v", got, DefaultWaits)
	}
	short := Waits{1, 2, 3, 4, 5, 6, 7, 8}
	if got := New(Options{Waits: short}).options.Waits; got != short {
		t.Errorf("got %+v, want %+v", got, short)
	}
}

func TestDialsTheGameByDefault(t *testing.T) {
	alreadyEnded, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := New(Options{}).options.Dial(alreadyEnded)
	var failed *net.OpError
	if !errors.As(err, &failed) || failed.Addr.String() != "127.0.0.1:2942" {
		t.Errorf("got %v, want a canceled dial of 127.0.0.1:2942", err)
	}
	conn, err := connect(nil, passphrase.NewSecret("secret"))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if got := conn.CanonicalTarget(); got != "passthrough:///127.0.0.1:2942" {
		t.Errorf("target %q", got)
	}
}

func TestRealLoopback(t *testing.T) {
	r := newRig(t)
	addr := telemetrytest.Listen(t, r.game)
	r.options.Dial = r.dial(func(ctx context.Context) (net.Conn, error) {
		return new(net.Dialer).DialContext(ctx, "tcp", addr)
	})
	r.run()
	deadline := time.Now().Add(10 * time.Second)
	for sequence := uint64(1); len(r.of("frame")) < 3; sequence++ {
		if time.Now().After(deadline) {
			t.Fatal("no three frames within 10 s")
		}
		r.game.Send(flying(sequence))
		time.Sleep(10 * time.Millisecond)
	}
	if s, err := r.client.Trigger(t.Context(), "v_lights"); err != nil || s != triggerOK {
		t.Errorf("Trigger: %v, %v", s, err)
	}
	if calls := r.game.Calls(); slices.ContainsFunc(calls, func(c telemetrytest.Call) bool { return c.Passphrase != "secret" }) {
		t.Error("a call without the passphrase")
	}
	began := time.Now()
	r.cancel()
	<-r.ended
	if took := time.Since(began); took > time.Second {
		t.Errorf("Run ended after %v", took)
	}
}

func TestSessionsLeaveNothingBehind(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.run()
		for at := time.Duration(0); at < 2*time.Hour; at += 5 * time.Second {
			r.at(at)
			r.game.Send(flying(1))
			r.game.EndStream(nil)
			synctest.Wait()
		}
		if got := r.openConns.Load(); got != 0 {
			t.Errorf("%d connections open between two sessions", got)
		}
		if got := len(r.of("frame")); got != 1440 {
			t.Errorf("%d frames, want 1440", got)
		}
	})
}
