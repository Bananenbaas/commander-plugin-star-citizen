package catalog_test

import (
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/frametest"
)

func TestEveryYesOrNoFieldChangesItsOwnValues(t *testing.T) {
	const (
		settings = "vehicle.state.flight.settings."
		boost    = "vehicle.state.flight.instruments.boost."
		power    = "vehicle.state.power."
		weapons  = "weapons.settings."
	)
	want := map[string]string{
		settings + "ifcs_spacebreak_enables_boost": "spacebrake_boost",
		settings + "ifcs_g_safe_disabled_by_boost": "g_safe_disabled_by_boost",
		settings + "advanced_hud_enabled_scm":      "advanced_hud_scm",
		settings + "advanced_hud_enabled_nav":      "advanced_hud_nav",
		settings + "advanced_hud_labels":           "advanced_hud_labels",
		settings + "course_prediction":             "course_prediction",
		settings + "flight_light_amplification":    "light_amplification",

		boost + "engaged":  "boost",
		boost + "critical": "boost_critical",

		power + "powerplants":        "power",
		power + "engines":            "engines",
		power + "weapons":            "weapons_power",
		power + "coolers":            "coolers",
		power + "life_support":       "life_support",
		power + "gravity_generators": "gravity_generators",
		power + "sensors":            "sensors",
		power + "shield_generators":  "shield_generators",
		power + "shield_emitters":    "shield_emitters",

		weapons + "fallback_convergence_distance": "fallback_convergence",
		weapons + "magnified_ui":                  "magnified_weapon_ui",
		weapons + "precision_lines":               "precision_lines",
		weapons + "staggered_fire":                "staggered_fire",
		weapons + "use_lag_pips":                  "lag_pips",
		weapons + "use_single_pips":               "single_pip",
		weapons + "use_fading_pips":               "fading_pips",
		weapons + "gimbals_locked":                "gimbals",

		"vehicle.state.lights_enabled":            "lights",
		"vehicle.state.flight.state.is_landed":    "landed",
		"vehicle.state.master_mode.spooled":       "master_mode_spool",
		"actor.state.location.armistice_zone":     "armistice",
		"actor.environment.breathable_atmosphere": "breathable",
		"game.menu_open":                          "pause_menu",
	}
	for setting, id := range map[string]string{
		"ifcs_coupled": "decoupled", "ifcs_esp": "esp", "ifcs_gravity_compensation": "gravity_compensation",
		"ifcs_g_safe": "g_safe", "ifcs_cruise_mode": "cruise", "ifcs_speed_limiter": "speed_limiter",
		"ifcs_proximity_assist": "proximity_assist", "ifcs_proximity_assist_landing": "proximity_assist_landing",
		"ifcs_stability": "stability_assist", "ifcs_core": "ifcs_core", "ifcs_wind_compensation": "wind_compensation",
		"ifcs_command_behaviour": "command_behavior",
	} {
		want[settings+setting+".enabled"], want[settings+setting+".active"] = id, id
	}

	before := shownFor(t, frametest.Full())
	tested := 0
	everyField(frametest.Full(), func(path string, _ protoreflect.Message, field protoreflect.FieldDescriptor) {
		if field.Kind() != protoreflect.BoolKind || field.IsList() {
			return
		}
		tested++
		f := frametest.Full()
		in, field := fieldAt(f, path)
		in.Set(field, protoreflect.ValueOfBool(!in.Get(field).Bool()))
		var changed []string
		for id, v := range shownFor(t, f).values {
			if v != before.values[id] {
				changed = append(changed, id)
			}
		}
		slices.Sort(changed)
		if !slices.Equal(changed, strings.Fields(want[path])) {
			t.Errorf("%s changes %q, want %q", path, changed, want[path])
		}
	})
	if tested != len(want) {
		t.Errorf("%d fields tested, want %d", tested, len(want))
	}
}
