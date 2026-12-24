package catalog

import "github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"

type life struct {
	downed         bool
	dead           bool
	healthWasZero  bool
	awaitingHealth bool
}

func (l *life) update(f *pb.TelemetryStreamResponse) {
	state := f.GetGame().GetState()
	if state == pb.GameState_GAME_STATE_FRONT_END {
		*l = life{}
		return
	}
	for _, e := range f.GetEvents().GetEvents() {
		switch e.GetType() {
		case pb.GameEvent_GAME_EVENT_TYPE_ACTOR_DOWNED:
			if !l.dead && !l.downed {
				*l = life{downed: true}
			}
		case pb.GameEvent_GAME_EVENT_TYPE_ACTOR_DEAD:
			*l = life{dead: true, healthWasZero: l.healthWasZero}
		case pb.GameEvent_GAME_EVENT_TYPE_ACTOR_SPAWN, pb.GameEvent_GAME_EVENT_TYPE_ACTOR_RESPAWN:
			*l = life{awaitingHealth: true}
		}
	}
	healthCounts := state == pb.GameState_GAME_STATE_IN_GAME
	if !healthCounts {
		return
	}
	health := current(f.GetActor().GetVitals().GetHealth())
	switch {
	case health <= 0 && !l.awaitingHealth:
		l.downed = !l.dead
		l.healthWasZero = true
	case health > 0 && l.healthWasZero:
		*l = life{}
	case health > 0:
		l.awaitingHealth = false
	}
}
