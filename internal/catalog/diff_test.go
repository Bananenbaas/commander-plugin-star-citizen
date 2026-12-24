package catalog

import (
	"slices"
	"testing"

	"github.com/Bananenbaas/commander-plugins/protocol"
)

// A color follows from the text beside it for now, so no frame can change the
// color alone. The comparison must not count on that.
func TestColorChangeAloneIsSent(t *testing.T) {
	before := &snapshot{
		signals: []protocol.Signal{{ID: "gear"}},
		values:  []protocol.Value{{ID: "hull", Text: "50%", Color: "#30E070"}, {ID: "speed", Text: "1 m/s"}},
	}
	after := &snapshot{
		signals: []protocol.Signal{{ID: "gear"}},
		values:  []protocol.Value{{ID: "hull", Text: "50%", Color: "#FF9000"}, {ID: "speed", Text: "1 m/s"}},
	}
	ch := diff(before, after)
	if want := after.values[:1]; !slices.Equal(ch.Values, want) || len(ch.Signals) != 0 {
		t.Errorf("change = %+v, want only %+v", ch, want)
	}
}
