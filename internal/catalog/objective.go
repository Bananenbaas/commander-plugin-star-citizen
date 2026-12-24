package catalog

import "github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"

type objective struct {
	text         string
	textRevision uint32
	afterGap     bool
}

func (o *objective) update(f *pb.TelemetryStreamResponse) {
	if f.GetGame().GetState() == pb.GameState_GAME_STATE_FRONT_END {
		*o = objective{}
		return
	}
	contract := f.GetActor().GetState().GetTrackedContract()
	if !isTracked(contract) {
		o.afterGap = true
		return
	}
	revision := contract.GetRevision()
	if details := contract.GetDetails(); details != nil {
		*o = objective{text: clean(details.GetCurrentObjective().GetText()), textRevision: revision}
	} else if o.afterGap && revision != o.textRevision {
		*o = objective{}
	}
	o.afterGap = false
}

func isTracked(contract *pb.ActorContract) bool { return contract.GetRevision() != 0 }
