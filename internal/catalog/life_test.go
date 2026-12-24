package catalog_test

import (
	"math"
	"testing"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/frametest"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
)

const (
	spawnEvent   = pb.GameEvent_GAME_EVENT_TYPE_ACTOR_SPAWN
	deadEvent    = pb.GameEvent_GAME_EVENT_TYPE_ACTOR_DEAD
	enterEvent   = pb.GameEvent_GAME_EVENT_TYPE_ACTOR_ENTER_SEAT
	respawnEvent = pb.GameEvent_GAME_EVENT_TYPE_ACTOR_RESPAWN
	downedEvent  = pb.GameEvent_GAME_EVENT_TYPE_ACTOR_DOWNED
)

func withEvents(f *pb.TelemetryStreamResponse, types ...pb.GameEvent_GameEventType) *pb.TelemetryStreamResponse {
	f.Events = &pb.EventsFrame{}
	for _, t := range types {
		f.Events.Events = append(f.Events.Events, &pb.GameEvent{Type: t})
	}
	return f
}

func withHealth(f *pb.TelemetryStreamResponse, health float32) *pb.TelemetryStreamResponse {
	f.Actor.Vitals.Health.Current = health
	return f
}

func TestLife(t *testing.T) {
	at := func(health float32, types ...pb.GameEvent_GameEventType) *pb.TelemetryStreamResponse {
		return withEvents(withHealth(frametest.OnFoot(), health), types...)
	}
	in := func(state pb.GameState, f *pb.TelemetryStreamResponse) *pb.TelemetryStreamResponse {
		f.Game.State = state
		return f
	}
	const (
		loading = pb.GameState_GAME_STATE_LOADING
		menu    = pb.GameState_GAME_STATE_FRONT_END
	)
	noMax := at(0)
	noMax.Actor.Vitals.Health.Max = 0
	deadWithoutActor := at(0, deadEvent)
	deadWithoutActor.Actor = nil

	type step struct {
		f            *pb.TelemetryStreamResponse
		downed, dead bool
	}
	for name, steps := range map[string][]step{
		"healthy":                                     {{at(100), false, false}, {at(1), false, false}},
		"other events":                                {{at(100, enterEvent, 99), false, false}},
		"downed, then helped up":                      {{at(5, downedEvent), true, false}, {at(0), true, false}, {at(20), false, false}},
		"downed above 0 stays":                        {{at(5, downedEvent), true, false}, {at(8), true, false}},
		"downed at 0":                                 {{at(0, downedEvent), true, false}, {at(20), false, false}},
		"downed twice":                                {{at(0, downedEvent), true, false}, {at(20), false, false}, {at(5, downedEvent), true, false}, {at(6), true, false}},
		"no event, health at 0":                       {{at(100), false, false}, {at(0), true, false}, {at(0), true, false}, {at(20), false, false}},
		"health below 0":                              {{at(-3), true, false}},
		"no health at all":                            {{noMax, false, false}},
		"downed, then dead":                           {{at(0, downedEvent), true, false}, {at(0, deadEvent), false, true}, {at(0), false, true}},
		"downed at 0, downed again when healthy":      {{at(0), true, false}, {at(100, downedEvent), false, false}},
		"dead, downed, dead":                          {{at(5, deadEvent), false, true}, {at(5, downedEvent), false, true}, {at(5, deadEvent), false, true}},
		"dead, downed, at 0, recovered":               {{at(5, deadEvent), false, true}, {at(5, downedEvent), false, true}, {at(0), false, true}, {at(100), false, false}},
		"dead, downed at 0, recovered":                {{at(0, deadEvent), false, true}, {at(0, downedEvent), false, true}, {at(100), false, false}},
		"downed at 0, dead without an actor, healthy": {{at(0), true, false}, {deadWithoutActor, false, true}, {at(100), false, false}},
		"downed at 0, dead and healthy in one frame":  {{at(0), true, false}, {at(100, deadEvent), false, false}, {at(100), false, false}},
		"dead, then respawn":                          {{at(0, deadEvent), false, true}, {at(100, respawnEvent), false, false}},
		"dead above 0, respawn":                       {{at(50, deadEvent), false, true}, {at(60), false, true}, {at(60, respawnEvent), false, false}},
		"dead, then spawn":                            {{at(50, deadEvent), false, true}, {at(60, spawnEvent), false, false}},
		"dead, no more events":                        {{at(0, deadEvent), false, true}, {at(100), false, false}},
		"dead before health is 0":                     {{at(5, deadEvent), false, true}, {at(0), false, true}, {at(100), false, false}},
		"downed, then respawn":                        {{at(5, downedEvent), true, false}, {at(5, respawnEvent), false, false}},
		"downed, then spawn":                          {{at(5, downedEvent), true, false}, {at(5, spawnEvent), false, false}},
		"respawn at 0":                                {{at(0, deadEvent), false, true}, {at(0, respawnEvent), false, false}, {at(0), false, false}, {at(100), false, false}, {at(0), true, false}},
		"spawn at 0":                                  {{at(0, spawnEvent), false, false}, {at(0), false, false}, {at(100), false, false}, {at(0), true, false}},
		"respawn at 0, downed":                        {{at(0, respawnEvent), false, false}, {at(0, downedEvent), true, false}, {at(0), true, false}, {at(20), false, false}, {at(0), true, false}},
		"respawn at 0, dead":                          {{at(0, respawnEvent), false, false}, {at(0, deadEvent), false, true}, {at(0), false, true}, {at(100), false, false}, {at(0), true, false}},
		"respawn while loading":                       {{in(loading, at(0, respawnEvent)), false, false}, {at(0), false, false}, {at(100), false, false}, {at(0), true, false}},
		"all in one frame":                            {{at(100, downedEvent, deadEvent, respawnEvent), false, false}},
		"odd health":                                  {{at(0, downedEvent), true, false}, {at(float32(math.NaN())), true, false}, {at(float32(math.Inf(1))), true, false}},
		"kept while loading":                          {{at(0, deadEvent), false, true}, {frametest.Loading(), false, true}, {at(100, respawnEvent), false, false}},
		"event while loading":                         {{at(0, deadEvent), false, true}, {in(loading, at(0, respawnEvent)), false, false}},
		"health while loading":                        {{in(loading, at(0)), false, false}},
		"main menu":                                   {{at(5, downedEvent), true, false}, {frametest.Menu(), false, false}, {at(5), false, false}},
		"dead, main menu":                             {{at(5, deadEvent), false, true}, {in(menu, at(5, deadEvent)), false, false}, {at(5), false, false}},
	} {
		t.Run(name, func(t *testing.T) {
			b := newBoard(t)
			for i, s := range steps {
				b.frame(s.f)
				if downed, dead := b.signals["downed"], b.signals["dead"]; downed != s.downed || dead != s.dead {
					t.Errorf("step %d: downed %v, dead %v, want %v, %v", i+1, downed, dead, s.downed, s.dead)
				}
			}
		})
	}
}

func TestLostConnectionForgetsLife(t *testing.T) {
	b := newBoard(t)
	b.frame(withEvents(withHealth(frametest.OnFoot(), 5), downedEvent))
	b.wantSignals(map[string]bool{"downed": true})
	b.link(catalog.LinkOffline)
	b.frame(withHealth(frametest.OnFoot(), 5))
	b.wantSignals(map[string]bool{"downed": false})
}

func TestHealthAtZeroCountsAfterNewConnection(t *testing.T) {
	b := newBoard(t)
	b.frame(withEvents(withHealth(frametest.OnFoot(), 0), respawnEvent))
	b.wantSignals(map[string]bool{"downed": false})
	b.link(catalog.LinkOffline)
	b.link(catalog.LinkConnected)
	b.frame(withHealth(frametest.OnFoot(), 0))
	b.wantSignals(map[string]bool{"downed": true})
}
