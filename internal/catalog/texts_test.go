package catalog

import (
	"maps"
	"slices"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/Bananenbaas/commander-plugins/protocol"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/texts"
)

func wantSameIDs[Text any](t *testing.T, kind string, inCode map[string]bool, inFile map[string]Text) {
	t.Helper()
	code, file := slices.Sorted(maps.Keys(inCode)), slices.Sorted(maps.Keys(inFile))
	if !slices.Equal(code, file) {
		t.Errorf("%s in the code:\n%q\nin the file:\n%q", kind, code, file)
	}
}

func TestTheFileAndTheCodeHaveTheSameIDs(t *testing.T) {
	file := texts.English()
	ofValues, ofActions, ofSignals := map[string]bool{}, map[string]bool{}, map[string]bool{}
	ofGroups, ofSets := map[string]bool{}, map[string]bool{}
	for _, v := range values {
		ofValues[v.id], ofGroups[v.group] = true, true
		examples := file.Values[v.id].Examples
		if len(examples) == 0 {
			t.Errorf("value %s has no example", v.id)
		}
		isOneTextWithCommas := v.id == "location_path" || v.id == "universe_time"
		if strings.Contains(strings.Join(examples, ""), ", ") && !isOneTextWithCommas {
			t.Errorf("value %s has several examples in one text: %q", v.id, examples)
		}
	}
	for _, a := range Actions {
		ofActions[a.ID], ofGroups[a.Group] = true, true
		if a.Set != "" {
			ofSets[a.Set] = true
		}
		text := file.Actions[a.ID]
		if (text.Choice != "") != (a.Set != "") {
			t.Errorf("action %s of the set %q has the choice %q", a.ID, a.Set, text.Choice)
		}
		if (text.Warning != "") != a.NeedsConfirm {
			t.Errorf("action %s has the warning %q", a.ID, text.Warning)
		}
	}
	for _, s := range situations {
		ofSignals[s.id] = true
	}
	for _, s := range signals {
		ofSignals[s.id] = true
	}
	wantSameIDs(t, "values", ofValues, file.Values)
	wantSameIDs(t, "actions", ofActions, file.Actions)
	wantSameIDs(t, "signals", ofSignals, file.Signals)
	wantSameIDs(t, "groups", ofGroups, file.Groups)
	wantSameIDs(t, "sets", ofSets, file.Sets)
}

func TestNamesAreShortAndUnique(t *testing.T) {
	file := texts.English()
	names := map[string][]string{
		"group": slices.Collect(maps.Values(file.Groups)), "set": slices.Collect(maps.Values(file.Sets)),
		"signal": slices.Collect(maps.Values(file.Signals)),
	}
	for _, v := range file.Values {
		names["value"] = append(names["value"], v.Name)
	}
	for _, a := range file.Actions {
		names["action"] = append(names["action"], a.Name)
	}
	for kind, list := range names {
		slices.Sort(list)
		for i, name := range list {
			if utf8.RuneCountInString(name) > protocol.MaxText || i > 0 && name == list[i-1] {
				t.Errorf("%s %q is too long or comes twice", kind, name)
			}
		}
	}
	for id, word := range file.Words {
		if utf8.RuneCountInString(word) > protocol.MaxText {
			t.Errorf("word %s is too long", id)
		}
	}
}

func TestActionsOfOneSetAreInOneRow(t *testing.T) {
	file := texts.English()
	type row struct{ group, set string }
	members := map[row]int{}
	for i, a := range Actions {
		if a.Set == "" {
			continue
		}
		here := row{a.Group, a.Set}
		if members[here]++; members[here] > 1 && Actions[i-1].Set != a.Set {
			t.Errorf("%s is not next to the others of %s", a.ID, a.Set)
		}
	}
	for _, a := range Actions {
		name, isSplit := strings.CutPrefix(file.Actions[a.ID].Name, file.Sets[a.Set]+": ")
		if a.Set != "" {
			first, size := utf8.DecodeRuneInString(name)
			choice := string(unicode.ToUpper(first)) + name[size:]
			if !isSplit || choice != file.Actions[a.ID].Choice || members[row{a.Group, a.Set}] < 2 {
				t.Errorf("%s: %+v in %s", a.ID, file.Actions[a.ID], a.Set)
			}
		}
	}
	for _, a := range Actions {
		if a.Set != "" || a.Group == "emotes" {
			continue
		}
		start, _, isSplit := strings.Cut(file.Actions[a.ID].Name, ": ")
		for _, other := range Actions {
			if isSplit && other.ID != a.ID && other.Group == a.Group && strings.HasPrefix(file.Actions[other.ID].Name, start+": ") {
				t.Errorf("%s and %s belong together", a.ID, other.ID)
			}
		}
	}
}
