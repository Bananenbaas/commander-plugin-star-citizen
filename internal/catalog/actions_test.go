package catalog_test

import (
	"slices"
	"testing"

	"github.com/Bananenbaas/commander-plugins/protocol"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/texts"
)

func TestActionsOfTheFirstVersionStayTheSame(t *testing.T) {
	for id, game := range map[string]string{
		"gear":                    "v_toggle_landing_system",
		"lights":                  "v_lights",
		"flight_ready":            "v_flightready",
		"vtol":                    "v_vtol_toggle",
		"power":                   "v_power_toggle",
		"shields_power":           "v_power_toggle_shields",
		"weapons_power":           "v_power_toggle_weapons",
		"engines_power":           "v_power_toggle_thrusters",
		"decoupled":               "v_ifcs_vector_decoupling_toggle",
		"cruise":                  "v_ifcs_throttle_swap_mode",
		"master_mode":             "v_master_mode_cycle",
		"quantum_drive":           "v_toggle_qdrive_engagement",
		"quantum_mode":            "v_set_quantum_mode",
		"flight_mode":             "v_set_flight_mode",
		"guns_mode":               "v_set_guns_mode",
		"mining_mode":             "v_set_mining_mode",
		"salvage_mode":            "v_set_salvage_mode",
		"scan_mode":               "v_set_scan_mode",
		"scan":                    "v_scanning_trigger_scan",
		"ping":                    "v_invoke_ping",
		"mining_module_1":         "v_mining_use_consumable1",
		"mining_module_2":         "v_mining_use_consumable2",
		"mining_module_3":         "v_mining_use_consumable3",
		"mining_module_permanent": "v_mining_use_permanent_modifier",
		"mining_laser_type":       "v_toggle_mining_laser_type",
		"jettison":                "v_jettison_volatile_cargo",
		"salvage_fracture":        "v_salvage_focus_fracture",
		"salvage_disintegrate":    "v_salvage_focus_disintegrate",
		"salvage_heads_all":       "v_salvage_focus_all_heads",
		"salvage_head_left":       "v_salvage_focus_left",
		"salvage_head_right":      "v_salvage_focus_right",
		"salvage_modifier":        "v_salvage_cycle_modifiers_focused",
		"salvage_gimbal":          "v_salvage_toggle_gimbal_mode",
		"night_vision":            "v_light_amplification_toggle",
		"atc_landing":             "v_atc_request",
		"atc_cargo":               "v_atc_loading_area_request",
	} {
		if got, known := catalog.ActionByID(id); !known || got.Game != game || got.NeedsConfirm {
			t.Errorf("ActionByID(%q) = %+v, %v, want %s", id, got, known, game)
		}
	}
}

func TestEveryActionIsAnotherOneInTheGame(t *testing.T) {
	seen := map[string]bool{}
	for _, a := range catalog.Actions {
		if a.Game == "" || seen[a.Game] {
			t.Errorf("%s sends %q, which is empty or comes twice", a.ID, a.Game)
		}
		seen[a.Game] = true
	}
}

func TestOnlyListedIDsAreActions(t *testing.T) {
	for _, id := range []string{"", "GEAR", "gear ", "v_lights", "v_eject"} {
		if got, ok := catalog.ActionByID(id); ok || got != (catalog.Action{}) {
			t.Errorf("ActionByID(%q) = %+v, %v, want nothing", id, got, ok)
		}
	}
}

func TestDangerousActionsAreOnlyForACommanderThatCanConfirm(t *testing.T) {
	dangerous := map[string]string{"self_destruct": "v_self_destruct", "eject": "v_eject", "emergency_exit": "v_emergency_exit"}
	offered := func(features ...string) []string { return ids(catalog.New(texts.English()).Hello(features).Actions) }
	for _, a := range catalog.Actions {
		game, isDangerous := dangerous[a.ID]
		if a.NeedsConfirm != isDangerous || isDangerous && a.Game != game {
			t.Errorf("%+v", a)
		}
		if got := slices.Contains(offered(), a.ID); got == isDangerous {
			t.Errorf("%s offered without features: %v", a.ID, got)
		}
		if got := slices.Contains(offered("other"), a.ID); got == isDangerous {
			t.Errorf("%s offered with another feature: %v", a.ID, got)
		}
		if !slices.Contains(offered("other", "confirm"), a.ID) {
			t.Errorf("%s is not offered to a Commander that can confirm", a.ID)
		}
	}
	for id := range dangerous {
		if _, known := catalog.ActionByID(id); !known {
			t.Errorf("%s is no action", id)
		}
	}
}

func TestIDs(t *testing.T) {
	h := catalog.New(texts.English()).Hello([]string{"confirm"})
	for _, list := range []struct {
		kind    string
		entries []protocol.Entry
		count   int
	}{{"signal", h.Signals, 32}, {"value", h.Values, 180}, {"action", h.Actions, 193}} {
		if len(list.entries) != list.count {
			t.Errorf("%d %ss, want %d", len(list.entries), list.kind, list.count)
		}
		seen, names := map[string]bool{}, map[string]bool{}
		for _, e := range list.entries {
			if !protocol.ValidID(e.ID) || seen[e.ID] {
				t.Errorf("%s %q is not valid or comes twice", list.kind, e.ID)
			}
			seen[e.ID] = true
			if e.Name == "" || len([]rune(e.Name)) > protocol.MaxText || names[e.Name] {
				t.Errorf("%s %q has the name %q", list.kind, e.ID, e.Name)
			}
			names[e.Name] = true
		}
	}
}
