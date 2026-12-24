package catalog

import (
	"testing"
	"time"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/frametest"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/texts"
)

func panicsWhileShown(t *testing.T, c *Catalog, f *pb.TelemetryStreamResponse, now time.Time) {
	t.Helper()
	last := &values[len(values)-1]
	show := last.show
	last.show = func(*view) (string, string) { panic("halfway") }
	defer func() {
		last.show = show
		if recover() == nil {
			t.Error("the frame did not panic")
		}
	}()
	c.Frame(f, now)
}

func TestFrameThatPanicsHalfwayLeavesNothingBehind(t *testing.T) {
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	down := frametest.OnFoot()
	down.Actor.Vitals.Health.Current = 0
	c := New(texts.English())
	c.Frame(down, now)
	now = now.Add(situationHold)
	c.Tick(now)

	bad := frametest.Pilot()
	bad.Vehicle.State.Flight.Instruments.Speed = 999
	bad.Actor.State.TrackedContract.Revision = 4
	bad.Actor.State.TrackedContract.Details.CurrentObjective.Text = "Another"
	panicsWhileShown(t, c, bad, now)

	if ch := c.Tick(now.Add(time.Hour)); !ch.Empty() {
		t.Errorf("a later tick shows %+v", ch)
	}
	if ch := c.Frame(down, now.Add(time.Hour)); !ch.Empty() {
		t.Errorf("the frame from before shows %+v", ch)
	}
}
