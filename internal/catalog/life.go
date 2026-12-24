package catalog

import "github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"

// life follows whether the player is downed or dead. The game tells that in
// events, but not always, so the health counts too.
type life struct {
	downed bool
	dead   bool
	// atZero: the health was 0 since the player went down or died. Only then
	// does health above 0 mean recovery: the event can come before the health
	// drops.
	atZero         bool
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
			if !l.downed {
				l.downed, l.atZero = true, false
			}
			l.awaitingHealth = false
		case pb.GameEvent_GAME_EVENT_TYPE_ACTOR_DEAD:
			*l = life{dead: true, atZero: l.dead && l.atZero}
		case pb.GameEvent_GAME_EVENT_TYPE_ACTOR_SPAWN, pb.GameEvent_GAME_EVENT_TYPE_ACTOR_RESPAWN:
			*l = life{awaitingHealth: true}
		}
	}
	if state != pb.GameState_GAME_STATE_IN_GAME {
		return // while loading, 0 can mean that there is no health yet
	}
	health := current(f.GetActor().GetVitals().GetHealth())
	switch {
	case health <= 0 && !l.awaitingHealth:
		l.downed = !l.dead
		l.atZero = true
	case health > 0 && l.atZero:
		*l = life{}
	case health > 0:
		l.awaitingHealth = false
	}
}
