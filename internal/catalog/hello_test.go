package catalog_test

import (
	"bytes"
	"slices"
	"testing"
	"unicode/utf8"

	"github.com/Bananenbaas/commander-plugins/protocol"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/texts"
)

const maxHelloLine = 56 << 10

func helloFor(features ...string) protocol.Hello {
	return catalog.New(texts.English()).Hello(features)
}

func helloLine(t *testing.T, features ...string) []byte {
	t.Helper()
	var line bytes.Buffer
	if err := protocol.New(new(bytes.Buffer), &line).SendHello(helloFor(features...)); err != nil {
		t.Fatal(err)
	}
	return line.Bytes()
}

func TestHelloFitsInALine(t *testing.T) {
	for name, line := range map[string][]byte{"without features": helloLine(t), "with confirm": helloLine(t, "confirm")} {
		t.Logf("the hello %s takes %d bytes", name, len(line))
		if len(line) > maxHelloLine || line[len(line)-1] != '\n' || bytes.Count(line, []byte("\n")) != 1 {
			t.Errorf("the hello %s takes %d bytes, at most %d fit", name, len(line), maxHelloLine)
		}
	}
}

func TestHelloFillsCommandersMenu(t *testing.T) {
	line := helloLine(t, "confirm")
	for _, entry := range []string{
		`{"id":"speed","name":"Speed","group":"Flight","example":["163 m/s"]}`,
		`{"id":"speed_or_eta","name":"Speed, or quantum time left","group":"Flight","example":["163 m/s","QT 1:24"]}`,
		`{"id":"missile_warning","name":"Incoming missile warning","group":"Warnings and faults","example":["None","Minor","Major","No power"]}`,
		`{"id":"location_path","name":"Full location","group":"Location and environment","example":["Stanton, Hurston, Lorville"]}`,
		`{"id":"gear","name":"Landing gear: toggle","group":"Ship","set":"Landing gear","choice":"Toggle"}`,
		`{"id":"operator_mode_next","name":"Operator mode: next","group":"Modes and activity","set":"Operator mode","choice":"Next","relative":true}`,
		`{"id":"ping","name":"` + texts.English().Actions["ping"].Name + `","group":"Scanning"}`,
		`{"id":"eject","name":"Eject","group":"Danger zone","confirm":true,"warning":"One press throws you out of your ship, and you can lose the ship."}`,
		`{"id":"jettison","name":"Jettison volatile cargo","group":"Danger zone"}`,
		`{"id":"in_game","name":"` + texts.English().Signals["in_game"] + `"}`,
	} {
		if !bytes.Contains(line, []byte(entry)) {
			t.Errorf("the hello doesn't hold %s", entry)
		}
	}
}

func TestEveryEntryIsWithinCommandersLimits(t *testing.T) {
	fits := func(text string, limit int) bool { return utf8.RuneCountInString(text) <= limit }
	h := helloFor("confirm")
	for _, e := range slices.Concat(h.Values, h.Actions, h.Signals) {
		if !fits(e.Name, 64) || !fits(e.Group, 64) || !fits(e.Set, 64) || !fits(e.Choice, 64) || !fits(e.Warning, 200) {
			t.Errorf("a text is too long: %+v", e)
		}
		if len(e.Examples) > 20 || slices.ContainsFunc(e.Examples, func(example string) bool { return example == "" || !fits(example, 64) }) {
			t.Errorf("%s has the examples %q", e.ID, e.Examples)
		}
	}
}

func TestEveryValueAndActionHasAGroup(t *testing.T) {
	h := helloFor("confirm")
	for _, e := range slices.Concat(h.Values, h.Actions) {
		if e.Group == "" {
			t.Errorf("%s has no group", e.ID)
		}
	}
}

func TestEveryGroupIsInOnePiece(t *testing.T) {
	h := helloFor("confirm")
	for kind, entries := range map[string][]protocol.Entry{"values": h.Values, "actions": h.Actions} {
		var groups []string
		for _, e := range entries {
			if len(groups) == 0 || groups[len(groups)-1] != e.Group {
				groups = append(groups, e.Group)
			}
		}
		t.Logf("%d %s in %d groups", len(entries), kind, len(groups))
		slices.Sort(groups)
		if len(slices.Compact(slices.Clone(groups))) != len(groups) {
			t.Errorf("a group of the %s comes in pieces: %q", kind, groups)
		}
	}
}

func TestEveryChoiceComesOnceInItsSet(t *testing.T) {
	type place struct{ group, set, choice string }
	seen := map[place]string{}
	for _, a := range helloFor("confirm").Actions {
		if (a.Set == "") != (a.Choice == "") {
			t.Errorf("%s has the set %q and the choice %q", a.ID, a.Set, a.Choice)
		}
		here := place{a.Group, a.Set, a.Choice}
		if other := seen[here]; a.Set != "" && other != "" {
			t.Errorf("%s and %s are both %q of %q", other, a.ID, a.Choice, a.Set)
		}
		seen[here] = a.ID
	}
}

func TestOnlyAChoiceThatStepsIsRelative(t *testing.T) {
	var steps []string
	for _, a := range helloFor("confirm").Actions {
		if a.Relative {
			steps = append(steps, a.ID)
		}
	}
	want := []string{
		"master_mode", "operator_mode_next", "operator_mode_previous", "speed_limiter_increase", "speed_limiter_decrease",
		"scan_angle_increase", "scan_angle_decrease", "salvage_beam_spacing_increase", "salvage_beam_spacing_decrease",
		"tractor_beam_distance_increase", "tractor_beam_distance_decrease",
	}
	if !slices.Equal(steps, want) {
		t.Errorf("relative:\n%q\nwant:\n%q", steps, want)
	}
}

func TestOnlyDangerousActionsAskForConfirmation(t *testing.T) {
	var asking []string
	for _, a := range helloFor("confirm").Actions {
		if a.Confirm != (a.Warning != "") {
			t.Errorf("%s: confirm %v with the warning %q", a.ID, a.Confirm, a.Warning)
		}
		if a.Confirm {
			asking = append(asking, a.ID)
		}
	}
	if want := []string{"self_destruct", "eject", "emergency_exit"}; !slices.Equal(asking, want) {
		t.Errorf("confirmation for %q, want %q", asking, want)
	}
	if line := helloLine(t); bytes.Contains(line, []byte(`"confirm":`)) || bytes.Contains(line, []byte(`"warning":`)) {
		t.Error("a Commander that can't confirm gets a dangerous action")
	}
}

func TestAValueIsInTheGroupOfTheActionsWithItsName(t *testing.T) {
	h := helloFor("confirm")
	for _, v := range h.Values {
		for _, a := range h.Actions {
			if (a.Name == v.Name || a.Set == v.Name) && a.Group != v.Group {
				t.Errorf("%q is in %q as a value, and %s in %q", v.Name, v.Group, a.ID, a.Group)
			}
		}
	}
}
