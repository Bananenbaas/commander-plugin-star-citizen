package catalog_test

import (
	"strings"
	"testing"

	"github.com/Bananenbaas/commander-plugins/protocol"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog"
)

func TestActions(t *testing.T) {
	want := []catalog.Action{
		{ID: "gear", Name: "Landing gear", Game: "v_toggle_landing_system"},
		{ID: "lights", Name: "Ship lights", Game: "v_lights"},
		{ID: "flight_ready", Name: "Flight ready", Game: "v_flightready"},
		{ID: "vtol", Name: "VTOL", Game: "v_vtol_toggle"},
		{ID: "power", Name: "Power", Game: "v_power_toggle"},
		{ID: "shields_power", Name: "Shields power", Game: "v_power_toggle_shields"},
		{ID: "weapons_power", Name: "Weapons power", Game: "v_power_toggle_weapons"},
		{ID: "engines_power", Name: "Engines power", Game: "v_power_toggle_thrusters"},
		{ID: "decoupled", Name: "Decoupled", Game: "v_ifcs_vector_decoupling_toggle"},
		{ID: "cruise", Name: "Cruise control", Game: "v_ifcs_throttle_swap_mode"},
		{ID: "master_mode", Name: "Master mode", Game: "v_master_mode_cycle"},
		{ID: "quantum_drive", Name: "Quantum drive", Game: "v_toggle_qdrive_engagement"},
		{ID: "quantum_mode", Name: "Quantum mode", Game: "v_set_quantum_mode"},
		{ID: "flight_mode", Name: "Flight mode", Game: "v_set_flight_mode"},
		{ID: "guns_mode", Name: "Guns mode", Game: "v_set_guns_mode"},
		{ID: "mining_mode", Name: "Mining mode", Game: "v_set_mining_mode"},
		{ID: "salvage_mode", Name: "Salvage mode", Game: "v_set_salvage_mode"},
		{ID: "scan_mode", Name: "Scan mode", Game: "v_set_scan_mode"},
		{ID: "scan", Name: "Scan", Game: "v_scanning_trigger_scan"},
		{ID: "ping", Name: "Ping", Game: "v_invoke_ping"},
		{ID: "mining_module_1", Name: "Mining module 1", Game: "v_mining_use_consumable1"},
		{ID: "mining_module_2", Name: "Mining module 2", Game: "v_mining_use_consumable2"},
		{ID: "mining_module_3", Name: "Mining module 3", Game: "v_mining_use_consumable3"},
		{ID: "mining_module_permanent", Name: "Permanent mining module", Game: "v_mining_use_permanent_modifier"},
		{ID: "mining_laser_type", Name: "Mining laser type", Game: "v_toggle_mining_laser_type"},
		{ID: "jettison", Name: "Jettison volatile cargo", Game: "v_jettison_volatile_cargo"},
		{ID: "salvage_fracture", Name: "Salvage tool: fracture", Game: "v_salvage_focus_fracture"},
		{ID: "salvage_disintegrate", Name: "Salvage tool: disintegrate", Game: "v_salvage_focus_disintegrate"},
		{ID: "salvage_heads_all", Name: "Salvage: all heads", Game: "v_salvage_focus_all_heads"},
		{ID: "salvage_head_left", Name: "Salvage: left head", Game: "v_salvage_focus_left"},
		{ID: "salvage_head_right", Name: "Salvage: right head", Game: "v_salvage_focus_right"},
		{ID: "salvage_modifier", Name: "Salvage: next modifier", Game: "v_salvage_cycle_modifiers_focused"},
		{ID: "salvage_gimbal", Name: "Salvage: gimbal mode", Game: "v_salvage_toggle_gimbal_mode"},
		{ID: "night_vision", Name: "Night vision", Game: "v_light_amplification_toggle"},
		{ID: "atc_landing", Name: "ATC: landing", Game: "v_atc_request"},
		{ID: "atc_cargo", Name: "ATC: cargo", Game: "v_atc_loading_area_request"},
	}
	offered := catalog.New().Hello().Actions
	if len(catalog.Actions) != len(want) || len(offered) != len(want) {
		t.Fatalf("%d actions, %d in the hello, want %d", len(catalog.Actions), len(offered), len(want))
	}
	for i, w := range want {
		if got := catalog.Actions[i]; got != w {
			t.Errorf("action %d = %+v, want %+v", i+1, got, w)
		}
		if got, entry := offered[i], (protocol.Entry{ID: w.ID, Name: w.Name}); got != entry {
			t.Errorf("action %d in the hello = %+v, want %+v", i+1, got, entry)
		}
		if got, ok := catalog.ActionByID(w.ID); !ok || got != w {
			t.Errorf("ActionByID(%q) = %+v, %v, want %+v", w.ID, got, ok, w)
		}
	}
}

func TestOnlyListedIDsAreActions(t *testing.T) {
	for _, id := range []string{"", "GEAR", "gear ", "eject", "v_lights", "v_eject"} {
		if got, ok := catalog.ActionByID(id); ok || got != (catalog.Action{}) {
			t.Errorf("ActionByID(%q) = %+v, %v, want nothing", id, got, ok)
		}
	}
}

func TestForbiddenActions(t *testing.T) {
	for _, a := range catalog.Actions {
		for _, word := range []string{"self_destruct", "eject", "emergency_exit"} {
			if strings.Contains(strings.ToLower(a.Game), word) {
				t.Errorf("%s can run %s", a.ID, a.Game)
			}
		}
	}
}

func TestIDs(t *testing.T) {
	h := catalog.New().Hello()
	for _, list := range []struct {
		kind    string
		entries []protocol.Entry
		count   int
	}{{"signal", h.Signals, 32}, {"value", h.Values, 19}, {"action", h.Actions, 36}} {
		if len(list.entries) != list.count {
			t.Errorf("%d %ss, want %d", len(list.entries), list.kind, list.count)
		}
		seen := map[string]bool{}
		for _, e := range list.entries {
			if !protocol.ValidID(e.ID) || seen[e.ID] {
				t.Errorf("%s %q is not valid or comes twice", list.kind, e.ID)
			}
			seen[e.ID] = true
			if e.Name == "" || len([]rune(e.Name)) > protocol.MaxText {
				t.Errorf("%s %q has the name %q", list.kind, e.ID, e.Name)
			}
		}
	}
}
