package catalog

import (
	"strconv"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/texts"
)

type contract struct {
	shown        contractTexts
	textRevision uint32
	afterGap     bool
}

type contractTexts struct {
	title, giver, objective string
	completed, total        uint32
	endsAtUnixMs            int64
}

func (c *contract) update(f *pb.TelemetryStreamResponse) {
	if f.GetGame().GetState() == pb.GameState_GAME_STATE_FRONT_END {
		*c = contract{}
		return
	}
	tracked := f.GetActor().GetState().GetTrackedContract()
	if !isTracked(tracked) {
		c.afterGap = true
		return
	}
	revision := tracked.GetRevision()
	if details := tracked.GetDetails(); details != nil {
		*c = contract{textRevision: revision, shown: contractTexts{
			title:        clean(details.GetTitle()),
			giver:        clean(details.GetGiverName()),
			objective:    clean(details.GetCurrentObjective().GetText()),
			completed:    details.GetObjectivesCompleted(),
			total:        details.GetObjectivesTotal(),
			endsAtUnixMs: details.GetEndsAtUnixMs(),
		}}
	} else if c.afterGap && revision != c.textRevision {
		*c = contract{}
	}
	c.afterGap = false
}

func isTracked(c *pb.ActorContract) bool { return c.GetRevision() != 0 }

func trackedContract(v *view) *contractTexts {
	if !isTracked(v.actor.GetTrackedContract()) {
		return nil
	}
	return &v.kept.contract.shown
}

func objectivesCompleted(t *texts.Texts, c *contractTexts) string {
	if c.total == 0 || c.total > maxObjectives || c.completed > c.total {
		return ""
	}
	return t.Fill(texts.PartOfTotal, strconv.Itoa(int(c.completed)), strconv.Itoa(int(c.total)))
}

func contractTimeLeft(v *view) (text, color string) {
	c, now := trackedContract(v), v.header.GetGameTimeUnixMs()
	if c == nil || c.endsAtUnixMs <= 0 || now <= 0 {
		return "", ""
	}
	return timeLeftText(v.texts, c.endsAtUnixMs-now), ""
}
