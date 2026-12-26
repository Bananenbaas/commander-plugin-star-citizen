package catalog_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/Bananenbaas/commander-plugins/protocol"
)

var actionsThatChangeAValue = map[string]string{
	"master_mode": "master_mode master_mode_scm master_mode_nav",
	"operator_mode": "flight_mode guns_mode quantum_mode scan_mode mining_mode salvage_mode refuel_mode " +
		"operator_mode_next operator_mode_previous",
	"decoupled":            "decoupled decoupled_on decoupled_off",
	"quantum_travel":       "quantum_drive",
	"gimbals":              "gimbal_lock gimbal_lock_on gimbal_lock_off",
	"staggered_fire":       "staggered_fire staggered_fire_on staggered_fire_off",
	"precision_lines":      "precision_lines precision_lines_on precision_lines_off",
	"lag_pips":             "lag_pips lag_pips_on lag_pips_off",
	"fading_pips":          "fading_pips fading_pips_on fading_pips_off",
	"magnified_weapon_ui":  "magnified_weapon_ui magnified_weapon_ui_on magnified_weapon_ui_off",
	"gear":                 "gear gear_deploy gear_retract",
	"lights":               "lights lights_on lights_off",
	"doors":                "doors doors_open doors_close",
	"door_locks":           "door_locks door_locks_lock door_locks_unlock",
	"vtol":                 "vtol vtol_on vtol_off",
	"transformation":       "wings wings_deploy wings_retract",
	"light_amplification":  "night_vision night_vision_on night_vision_off",
	"cruise":               "cruise cruise_on cruise_off",
	"speed_limiter":        "speed_limiter speed_limiter_on speed_limiter_off speed_limiter_increase speed_limiter_decrease",
	"g_safe":               "g_safe g_safe_on g_safe_off",
	"esp":                  "esp",
	"proximity_assist":     "proximity_assist proximity_assist_on proximity_assist_off",
	"stability_assist":     "stability_assist stability_assist_on stability_assist_off",
	"gravity_compensation": "gravity_compensation gravity_compensation_on gravity_compensation_off",
	"wind_compensation":    "wind_compensation wind_compensation_on wind_compensation_off",
	"command_behavior":     "auto_flaps auto_flaps_on auto_flaps_off",
	"ifcs_core":            "flight_computer flight_computer_on flight_computer_off",
	"engines":              "engines_power engines_power_on engines_power_off",
	"weapons_power":        "weapons_power weapons_power_on weapons_power_off",
	"shield_generators":    "shields_power shields_power_on shields_power_off",
}

type menuLine struct{ group, name string }

func lineOf(e protocol.Entry) menuLine {
	if e.Set != "" {
		return menuLine{e.Group, e.Set}
	}
	return menuLine{e.Group, e.Name}
}

func entryWithID(t *testing.T, entries []protocol.Entry, id string) protocol.Entry {
	t.Helper()
	i := slices.IndexFunc(entries, func(e protocol.Entry) bool { return e.ID == id })
	if i < 0 {
		t.Fatalf("%s isn't in the hello", id)
	}
	return entries[i]
}

func TestAValueAndTheActionsThatChangeItShareOneLine(t *testing.T) {
	h := helloFor("confirm")
	for value, actions := range actionsThatChangeAValue {
		want := lineOf(entryWithID(t, h.Values, value))
		for _, action := range strings.Fields(actions) {
			if got := lineOf(entryWithID(t, h.Actions, action)); got != want {
				t.Errorf("the value %s is %q and the action %s is %q", value, want, action, got)
			}
		}
	}
}

func TestNoOtherValueAndActionHaveTheSameName(t *testing.T) {
	h := helloFor("confirm")
	for _, v := range h.Values {
		for _, a := range h.Actions {
			isPair := slices.Contains(strings.Fields(actionsThatChangeAValue[v.ID]), a.ID)
			if lineOf(a).name == v.Name && !isPair {
				t.Errorf("the value %s and the action %s are both %q, but aren't in the list of pairs", v.ID, a.ID, v.Name)
			}
		}
	}
}
