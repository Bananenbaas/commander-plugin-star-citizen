package catalog_test

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/Bananenbaas/commander-plugins/protocol"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/frametest"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
)

func everyField(f *pb.TelemetryStreamResponse, do func(path string, in protoreflect.Message, field protoreflect.FieldDescriptor)) {
	var walk func(prefix string, m protoreflect.Message)
	walk = func(prefix string, m protoreflect.Message) {
		list := m.Descriptor().Fields()
		for i := range list.Len() {
			field := list.Get(i)
			path := prefix + string(field.Name())
			if field.Message() != nil && !field.IsList() && m.Has(field) {
				walk(path+".", m.Get(field).Message())
			}
			do(path, m, field)
		}
	}
	walk("", f.ProtoReflect())
}

func fieldAt(f *pb.TelemetryStreamResponse, path string) (protoreflect.Message, protoreflect.FieldDescriptor) {
	m := f.ProtoReflect()
	names := strings.Split(path, ".")
	for _, name := range names[:len(names)-1] {
		m = m.Get(m.Descriptor().Fields().ByName(protoreflect.Name(name))).Message()
	}
	return m, m.Descriptor().Fields().ByName(protoreflect.Name(names[len(names)-1]))
}

const (
	flightStateRows = "signal:gear signal:landed signal:vtol " +
		"value:gear value:landed value:vtol value:transformation "
	switchableRows = "signal:decoupled signal:cruise " +
		"value:decoupled value:cruise value:speed_limiter value:g_safe value:esp value:proximity_assist " +
		"value:proximity_assist_landing value:stability_assist value:gravity_compensation value:wind_compensation " +
		"value:command_behavior value:ifcs_core "
	settingsRows = switchableRows +
		"value:advanced_hud_scm value:advanced_hud_nav value:advanced_hud_labels value:course_prediction " +
		"value:g_safe_disabled_by_boost value:spacebrake_boost value:light_amplification "
	gMeterRows     = "value:g_force value:g_force_peak "
	boostRows      = "value:boost value:boost_critical value:boost_output value:boost_reserves "
	instrumentRows = gMeterRows + boostRows + "signal:low_fuel " +
		"value:fuel value:quantum_fuel value:speed value:altitude value:altitude_sea_level value:vertical_speed " +
		"value:heading value:atmospheric_density "
	annunciatorRows = "signal:missile_warning signal:warning signal:caution " +
		"value:missile_warning value:hit_warning value:proximity_warning value:shield_warning value:weapon_warning " +
		"value:power_warning value:thruster_warning value:cooling_warning value:quantum_drive_warning " +
		"value:radar_warning "
	quantumRows = "signal:quantum value:quantum_eta " +
		"value:quantum_travel "
	quantumTravelRows = quantumRows +
		"value:quantum_destination value:quantum_distance value:quantum_spool value:quantum_calibration "
	doorRows       = "signal:doors_locked " + "value:doors value:door_locks "
	masterModeRows = "signal:scm " + "value:master_mode value:master_mode_spool "
	powerRows      = "signal:shields signal:power signal:engines signal:weapons_power " +
		"value:power value:engines value:weapons_power value:shield_generators value:shield_emitters value:coolers " +
		"value:sensors value:life_support value:gravity_generators "
	shieldRows = "value:shields value:shield_front value:shield_back value:shield_left value:shield_right "
	flightRows = flightStateRows + settingsRows + instrumentRows
	shipRows   = flightRows + annunciatorRows + quantumTravelRows + doorRows + masterModeRows + powerRows + shieldRows +
		"signal:lights " + "value:lights value:ship value:ship_manufacturer value:vehicle_type value:hull value:speed_or_eta "

	weaponSettingRows = "value:gimbals value:staggered_fire value:precision_lines value:lag_pips value:single_pip " +
		"value:fading_pips value:magnified_weapon_ui value:fallback_convergence "
	numberedWeaponRows = "value:weapons_ready value:weapon_1_name value:weapon_1_status value:weapon_1_in_preset " +
		"value:weapon_2_name value:weapon_2_status value:weapon_2_in_preset value:weapon_3_name " +
		"value:weapon_3_status value:weapon_3_in_preset value:weapon_4_name value:weapon_4_status " +
		"value:weapon_4_in_preset "
	countermeasureRows = "value:decoys value:noise "
	weaponRows         = weaponSettingRows + numberedWeaponRows + countermeasureRows + "value:weapon_preset value:weapon_preset_number "

	feedbackAngularRows = "value:ff_pitch_resistance value:ff_pitch_damping value:ff_roll_resistance value:ff_roll_damping " +
		"value:ff_yaw_resistance value:ff_yaw_damping "
	feedbackLinearRows = "value:ff_lateral_resistance value:ff_lateral_damping value:ff_longitudinal_resistance " +
		"value:ff_longitudinal_damping value:ff_vertical_resistance value:ff_vertical_damping "
	feedbackRows = feedbackAngularRows + feedbackLinearRows + "value:ff_gunfire value:ff_stick_shaker "

	seatRows      = shipRows + weaponRows + feedbackRows
	situationRows = "signal:pilot " + "value:situation "
	seatedRows    = situationRows + "value:operator_mode value:crew_role value:seat_name "
	vitalsRows    = "signal:low_oxygen " +
		"value:health value:oxygen value:hunger value:thirst value:body_temp value:heart_rate value:gravity " +
		"value:pressure value:intoxication "
	placeRows       = "value:location value:location_path value:star_system "
	locationRows    = "signal:armistice " + placeRows + "value:armistice value:jurisdiction "
	contractRows    = "value:objective value:objectives_completed value:contract value:contract_giver value:contract_time_left "
	environmentRows = "value:breathable value:external_temp value:radiation "
	actorStateRows  = seatedRows + locationRows + contractRows + "signal:crimestat " +
		"value:movement value:credits value:crimestat value:player_name "
	everythingInPlay = "signal:in_game " + seatRows + vitalsRows + actorStateRows + environmentRows

	memoryRows  = "value:video_memory_used value:video_memory_budget "
	networkRows = "value:server_ping value:packet_loss value:network_received value:network_sent "
	serverRows  = "value:server_fps value:server_frame_time_min value:server_frame_time_max value:server_hitches "
	debugRows   = memoryRows + networkRows + serverRows +
		"value:fps value:frame_time value:main_thread_time value:render_thread_time value:gpu_frame_time " +
		"value:universe_time value:shard "
	gameRows = debugRows + "value:game_mode value:pause_menu "
)

func wantOnlyGone(t *testing.T, before, after *board, rows string) {
	t.Helper()
	gone := map[string]bool{}
	for _, row := range strings.Fields(rows) {
		gone[row] = true
	}
	for id, on := range after.signals {
		if gone["signal:"+id] {
			if !before.signals[id] {
				t.Errorf("signal %s was not on to begin with", id)
			}
			if on {
				t.Errorf("signal %s is still on", id)
			}
		} else if on != before.signals[id] {
			t.Errorf("signal %s = %v, want it unchanged", id, on)
		}
	}
	for id, v := range after.values {
		if gone["value:"+id] {
			if before.values[id].Text == "" {
				t.Errorf("value %s was empty to begin with", id)
			}
			if v != (protocol.Value{ID: id}) {
				t.Errorf("value %s = %+v, want it empty", id, v)
			}
		} else if v != before.values[id] {
			t.Errorf("value %s = %+v, want %+v", id, v, before.values[id])
		}
	}
}

func TestEveryMissingPart(t *testing.T) {
	full := newBoard(t)
	full.settle(busy())
	want := map[string]string{
		"header":                                                      "value:server_time value:contract_time_left",
		"vehicle":                                                     shipRows,
		"vehicle.state":                                               shipRows,
		"vehicle.state.doors":                                         doorRows,
		"vehicle.state.annunciators":                                  annunciatorRows,
		"vehicle.state.flight":                                        flightRows,
		"vehicle.state.flight.state":                                  flightStateRows,
		"vehicle.state.flight.settings":                               settingsRows,
		"vehicle.state.flight.settings.ifcs_coupled":                  "signal:decoupled value:decoupled",
		"vehicle.state.flight.settings.ifcs_cruise_mode":              "signal:cruise value:cruise",
		"vehicle.state.flight.settings.ifcs_esp":                      "value:esp",
		"vehicle.state.flight.settings.ifcs_gravity_compensation":     "value:gravity_compensation",
		"vehicle.state.flight.settings.ifcs_g_safe":                   "value:g_safe",
		"vehicle.state.flight.settings.ifcs_speed_limiter":            "value:speed_limiter",
		"vehicle.state.flight.settings.ifcs_proximity_assist":         "value:proximity_assist",
		"vehicle.state.flight.settings.ifcs_proximity_assist_landing": "value:proximity_assist_landing",
		"vehicle.state.flight.settings.ifcs_stability":                "value:stability_assist",
		"vehicle.state.flight.settings.ifcs_core":                     "value:ifcs_core",
		"vehicle.state.flight.settings.ifcs_wind_compensation":        "value:wind_compensation",
		"vehicle.state.flight.settings.ifcs_command_behaviour":        "value:command_behavior",
		"vehicle.state.flight.instruments":                            instrumentRows,
		"vehicle.state.flight.instruments.g_meter":                    gMeterRows,
		"vehicle.state.flight.instruments.boost":                      boostRows,
		"vehicle.state.power":                                         powerRows,
		"vehicle.state.shields":                                       shieldRows,
		"vehicle.state.master_mode":                                   masterModeRows,
		"vehicle.state.quantum_travel":                                quantumTravelRows,
		"vehicle.state.quantum_travel.destination":                    "value:quantum_destination",
		"actor":                                everythingInPlay,
		"actor.vitals":                         vitalsRows,
		"actor.vitals.health":                  "value:health",
		"actor.vitals.oxygen":                  "signal:low_oxygen value:oxygen",
		"actor.vitals.hunger":                  "value:hunger",
		"actor.vitals.thirst":                  "value:thirst",
		"actor.vitals.body_temperature":        "value:body_temp",
		"actor.environment":                    environmentRows,
		"actor.state":                          seatRows + actorStateRows,
		"actor.state.location":                 locationRows,
		"actor.state.location.hierarchy":       placeRows,
		"actor.state.location.jurisdiction":    "value:jurisdiction",
		"actor.state.tracked_contract":         contractRows,
		"actor.state.tracked_contract.details": contractRows,
		"actor.state.tracked_contract.details.current_objective": "value:objective",
		"weapons":                  weaponRows,
		"weapons.settings":         weaponSettingRows,
		"weapons.weapons":          numberedWeaponRows,
		"weapons.countermeasures":  countermeasureRows,
		"events":                   "value:player_event",
		"events.events":            "value:player_event",
		"force_feedback":           feedbackRows,
		"force_feedback.angular":   feedbackAngularRows,
		"force_feedback.linear":    feedbackLinearRows,
		"force_feedback.angular.x": "value:ff_pitch_resistance value:ff_pitch_damping",
		"force_feedback.angular.y": "value:ff_roll_resistance value:ff_roll_damping",
		"force_feedback.angular.z": "value:ff_yaw_resistance value:ff_yaw_damping",
		"force_feedback.linear.x":  "value:ff_lateral_resistance value:ff_lateral_damping",
		"force_feedback.linear.y":  "value:ff_longitudinal_resistance value:ff_longitudinal_damping",
		"force_feedback.linear.z":  "value:ff_vertical_resistance value:ff_vertical_damping",
		"game":                     gameRows + everythingInPlay,
		"game.debug":               debugRows,
		"game.debug.vram":          memoryRows,
		"game.debug.network":       networkRows,
		"game.debug.server":        serverRows,
	}
	var paths []string
	everyField(busy(), func(path string, in protoreflect.Message, field protoreflect.FieldDescriptor) {
		if field.Message() != nil && in.Has(field) {
			paths = append(paths, path)
		}
	})
	for path := range want {
		if !slices.Contains(paths, path) {
			t.Errorf("%s is not in the frame", path)
		}
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			f := busy()
			in, field := fieldAt(f, path)
			in.Clear(field)
			b := newBoard(t)
			b.settle(f)
			if path == "game" {
				b.wantText("status", "Connected")
				b.values["status"] = full.values["status"]
			}
			if path == "vehicle.state.quantum_travel" {
				wantSpeedInstead(t, full, b)
			}
			if want[path] == "" {
				t.Error("nobody uses this part")
			}
			wantOnlyGone(t, full, b, want[path])
		})
	}
}

func TestMissingNumbers(t *testing.T) {
	f := busy()
	f.Vehicle.State.Health = nil
	f.Vehicle.State.Flight.Instruments.QuantumFuel = nil
	f.Vehicle.State.QuantumTravel.EtaSeconds = nil
	f.Vehicle.State.QuantumTravel.RemainingDistanceM = nil
	f.Vehicle.State.Flight.Instruments.Altitude = nil
	f.Game.Debug.GpuMs = nil
	f.Actor.State.TrackedContract.Details.EndsAtUnixMs = nil
	full, b := newBoard(t), newBoard(t)
	full.settle(busy())
	b.settle(f)
	wantSpeedInstead(t, full, b)
	wantOnlyGone(t, full, b, "value:hull value:quantum_fuel value:quantum_eta value:quantum_distance value:altitude_sea_level value:gpu_frame_time value:contract_time_left")
}

func TestUnknownEnumNumbers(t *testing.T) {
	full := newBoard(t)
	full.settle(busy())
	want := map[string]string{
		"vehicle.state.type":                        "value:vehicle_type",
		"vehicle.state.doors.open_state":            "value:doors",
		"vehicle.state.doors.lock_state":            "signal:doors_locked value:door_locks",
		"vehicle.state.annunciators.pwr":            "signal:caution value:power_warning",
		"vehicle.state.annunciators.misl":           "signal:missile_warning signal:warning value:missile_warning",
		"vehicle.state.annunciators.cool":           "value:cooling_warning",
		"vehicle.state.annunciators.hit":            "value:hit_warning",
		"vehicle.state.annunciators.prox":           "value:proximity_warning",
		"vehicle.state.annunciators.qdrv":           "value:quantum_drive_warning",
		"vehicle.state.annunciators.radr":           "value:radar_warning",
		"vehicle.state.annunciators.shld":           "value:shield_warning",
		"vehicle.state.annunciators.thr":            "value:thruster_warning",
		"vehicle.state.annunciators.wpn":            "value:weapon_warning",
		"vehicle.state.flight.state.gear":           "signal:gear value:gear",
		"vehicle.state.flight.state.vtol":           "signal:vtol value:vtol",
		"vehicle.state.flight.state.transformation": "value:transformation",
		"vehicle.state.master_mode.mode":            "signal:scm value:master_mode",
		"vehicle.state.quantum_travel.state":        quantumRows,
		"actor.state.locomotion":                    seatedRows + seatRows + "value:movement",
		"actor.state.crew_role":                     situationRows + "value:crew_role",
		"actor.state.operator_mode":                 "value:operator_mode",
		"game.state":                                everythingInPlay + "value:pause_menu",
	}
	tested := 0
	everyField(busy(), func(path string, _ protoreflect.Message, field protoreflect.FieldDescriptor) {
		if field.Kind() != protoreflect.EnumKind {
			return
		}
		tested++
		t.Run(path, func(t *testing.T) {
			f := busy()
			in, field := fieldAt(f, path)
			in.Set(field, protoreflect.ValueOfEnum(99))
			b := newBoard(t)
			b.settle(f)
			if path == "game.state" {
				b.wantText("status", "Connected")
				b.values["status"] = full.values["status"]
			}
			if path == "vehicle.state.quantum_travel.state" {
				wantSpeedInstead(t, full, b)
			}
			wantOnlyGone(t, full, b, want[path])
		})
	})
	if tested != len(want) {
		t.Errorf("only %d enum fields", tested)
	}
}

var plausible = map[string]*regexp.Regexp{
	"shields":              regexp.MustCompile(`^(\d\d?%|100%|off)?$`),
	"hull":                 percentage,
	"fuel":                 percentage,
	"quantum_fuel":         percentage,
	"quantum_eta":          regexp.MustCompile(`^(\d\d?:[0-5]\d)?$`),
	"speed":                regexp.MustCompile(`^(\d{1,4} m/s|\d{1,3}(,\d{3})? km/s)?$`),
	"speed_or_eta":         regexp.MustCompile(`^(QT \d\d?:[0-5]\d|\d{1,4} m/s|\d{1,3}(,\d{3})? km/s)?$`),
	"altitude":             regexp.MustCompile(`^(\d{1,4} m|\d{2,4}\.\d km)?$`),
	"health":               percentage,
	"oxygen":               percentage,
	"hunger":               percentage,
	"thirst":               percentage,
	"altitude_sea_level":   regexp.MustCompile(`^(-?\d{1,4} m|-?\d{2,6}\.\d km)?$`),
	"vertical_speed":       regexp.MustCompile(`^(-?\d{1,4} m/s|-?\d{1,3}(,\d{3})? km/s)?$`),
	"heading":              regexp.MustCompile(`^([12]?\d?\d°|3[0-5]\d°)?$`),
	"g_force":              regexp.MustCompile(`^(-?\d{1,3}\.\d G)?$`),
	"g_force_peak":         regexp.MustCompile(`^(-?\d{1,3}\.\d G)?$`),
	"quantum_distance":     regexp.MustCompile(`^(\d{1,3} km|\d{1,3}\.\d Mm|\d{1,4}\.\d\d Gm)?$`),
	"heart_rate":           regexp.MustCompile(`^(\d{1,3} BPM)?$`),
	"gravity":              regexp.MustCompile(`^(\d{1,3}\.\d\d G)?$`),
	"pressure":             regexp.MustCompile(`^(\d{1,6} hPa)?$`),
	"atmospheric_density":  regexp.MustCompile(`^(\d{1,4}\.\d{3} kg/m³)?$`),
	"external_temp":        regexp.MustCompile(`^(-?\d{1,4} °C)?$`),
	"radiation":            regexp.MustCompile(`^(\d{1,6}\.\d{3})?$`),
	"contract_time_left":   regexp.MustCompile(`^((\d{1,3}:)?[0-5]?\d:[0-5]\d)?$`),
	"fps":                  regexp.MustCompile(`^(\d{1,4} FPS)?$`),
	"server_fps":           regexp.MustCompile(`^(\d{1,4} FPS)?$`),
	"frame_time":           regexp.MustCompile(`^(\d{1,5}\.\d ms)?$`),
	"gpu_frame_time":       regexp.MustCompile(`^(\d{1,5}\.\d ms)?$`),
	"server_ping":          regexp.MustCompile(`^(\d{1,5} ms)?$`),
	"packet_loss":          regexp.MustCompile(`^(\d{1,3}\.\d%)?$`),
	"video_memory_used":    regexp.MustCompile(`^(\d{1,4}\.\d GB)?$`),
	"network_received":     regexp.MustCompile(`^(\d{1,3} kbps|\d{1,4}\.\d Mbps)?$`),
	"server_time":          regexp.MustCompile(`^([012]\d:[0-5]\d UTC)?$`),
	"universe_time":        regexp.MustCompile(`^(\d{1,2} [A-Z][a-z]{2} \d{4}, [012]\d:[0-5]\d)?$`),
	"objectives_completed": regexp.MustCompile(`^(\d{1,3}/\d{1,3})?$`),
	"weapon_preset_number": regexp.MustCompile(`^(\d\d?)?$`),
	"decoys":               regexp.MustCompile(`^(\d{1,5})?$`),
	"shield_front":         regexp.MustCompile(`^(\d\d?%|100%|off)?$`),
	"shield_right":         regexp.MustCompile(`^(\d\d?%|100%|off)?$`),
	"boost_reserves":       percentage,
	"boost_output":         percentage,
	"quantum_spool":        percentage,
	"quantum_calibration":  percentage,
	"ff_gunfire":           regexp.MustCompile(`^(\d?[05]%|100%)?$`),
	"body_temp":            regexp.MustCompile(`^(\d{1,3} °C)?$`),
	"credits":              regexp.MustCompile(`^(\d{1,3}(,\d{3}){0,3})?$`),
	"crimestat":            regexp.MustCompile(`^\d?$`),
}

var percentage = regexp.MustCompile(`^(\d\d?%|100%)?$`)

func (b *board) wantPlausible() {
	b.t.Helper()
	for id, form := range plausible {
		if text := b.values[id].Text; !form.MatchString(text) {
			b.t.Errorf("value %s = %q", id, text)
		}
	}
}

func (b *board) wantCleanTexts() {
	b.t.Helper()
	for _, id := range []string{"ship", "location", "objective", "location_path", "contract", "seat_name", "weapon_1_name", "game_mode", "player_name", "shard"} {
		text := b.values[id].Text
		if utf8.RuneCountInString(text) > protocol.MaxText || !utf8.ValidString(text) || strings.ContainsFunc(text, unicode.IsControl) {
			b.t.Errorf("value %s = %q", id, text)
		}
	}
}

func TestBadNumbers(t *testing.T) {
	rows := map[string]string{
		"vehicle.state.health":                                      "value:hull",
		"vehicle.state.shields.level":                               "value:shields",
		"vehicle.state.flight.instruments.speed":                    "value:speed",
		"vehicle.state.flight.instruments.hydrogen_fuel":            "value:fuel signal:low_fuel",
		"vehicle.state.flight.instruments.quantum_fuel":             "value:quantum_fuel",
		"vehicle.state.flight.instruments.radar_altitude":           "value:altitude",
		"vehicle.state.quantum_travel.eta_seconds":                  "value:quantum_eta",
		"actor.vitals.health.current":                               "value:health",
		"actor.vitals.health.max":                                   "value:health",
		"actor.vitals.oxygen.current":                               "value:oxygen signal:low_oxygen",
		"actor.vitals.oxygen.max":                                   "value:oxygen signal:low_oxygen",
		"actor.vitals.hunger.current":                               "value:hunger",
		"actor.vitals.hunger.max":                                   "value:hunger",
		"actor.vitals.thirst.current":                               "value:thirst",
		"actor.vitals.thirst.max":                                   "value:thirst",
		"actor.vitals.body_temperature.current":                     "value:body_temp",
		"actor.vitals.body_temperature.max":                         "value:body_temp",
		"vehicle.state.quantum_travel.spool_ratio":                  "value:quantum_spool",
		"vehicle.state.quantum_travel.calibration_ratio":            "value:quantum_calibration",
		"vehicle.state.quantum_travel.remaining_distance_m":         "value:quantum_distance",
		"vehicle.state.flight.instruments.altitude":                 "value:altitude_sea_level",
		"vehicle.state.flight.instruments.vertical_speed_indicator": "value:vertical_speed",
		"vehicle.state.flight.instruments.atmospheric_density":      "value:atmospheric_density",
		"vehicle.state.flight.instruments.heading":                  "value:heading",
		"vehicle.state.flight.instruments.g_meter.current":          "value:g_force",
		"vehicle.state.flight.instruments.g_meter.max":              "value:g_force_peak",
		"vehicle.state.flight.instruments.boost.output":             "value:boost_output",
		"vehicle.state.flight.instruments.boost.reserves":           "value:boost_reserves",
		"actor.vitals.heart_rate":                                   "value:heart_rate",
		"actor.vitals.gravity":                                      "value:gravity",
		"actor.vitals.pressure":                                     "value:pressure",
		"actor.environment.external_temperature":                    "value:external_temp",
		"actor.environment.ambient_radiation_rate":                  "value:radiation",
		"game.debug.fps":                                            "value:fps",
		"game.debug.frame_time_ms":                                  "value:frame_time",
		"game.debug.main_thread_ms":                                 "value:main_thread_time",
		"game.debug.render_thread_ms":                               "value:render_thread_time",
		"game.debug.gpu_ms":                                         "value:gpu_frame_time",
		"game.debug.network.ping_ms":                                "value:server_ping",
		"game.debug.network.packet_loss_percent":                    "value:packet_loss",
		"game.debug.server.fps":                                     "value:server_fps",
		"game.debug.server.min_frame_time_ms":                       "value:server_frame_time_min",
		"game.debug.server.max_frame_time_ms":                       "value:server_frame_time_max",
		"force_feedback.gunfire":                                    "value:ff_gunfire",
		"force_feedback.stick_shaker":                               "value:ff_stick_shaker",
		"force_feedback.angular.x.resistance":                       "value:ff_pitch_resistance",
		"force_feedback.angular.x.damping":                          "value:ff_pitch_damping",
		"force_feedback.angular.y.resistance":                       "value:ff_roll_resistance",
		"force_feedback.angular.y.damping":                          "value:ff_roll_damping",
		"force_feedback.angular.z.resistance":                       "value:ff_yaw_resistance",
		"force_feedback.angular.z.damping":                          "value:ff_yaw_damping",
		"force_feedback.linear.x.resistance":                        "value:ff_lateral_resistance",
		"force_feedback.linear.x.damping":                           "value:ff_lateral_damping",
		"force_feedback.linear.y.resistance":                        "value:ff_longitudinal_resistance",
		"force_feedback.linear.y.damping":                           "value:ff_longitudinal_damping",
		"force_feedback.linear.z.resistance":                        "value:ff_vertical_resistance",
		"force_feedback.linear.z.damping":                           "value:ff_vertical_damping",
	}
	full := newBoard(t)
	full.settle(busy())
	full.wantPlausible()
	set := func(t *testing.T, path string, number float64) *board {
		f := busy()
		in, field := fieldAt(f, path)
		if field.Kind() == protoreflect.DoubleKind {
			in.Set(field, protoreflect.ValueOfFloat64(number))
		} else {
			in.Set(field, protoreflect.ValueOfFloat32(float32(number)))
		}
		b := newBoard(t)
		b.settle(f)
		b.wantPlausible()
		return b
	}
	tested := 0
	everyField(busy(), func(path string, _ protoreflect.Message, field protoreflect.FieldDescriptor) {
		if field.IsList() || field.Kind() != protoreflect.FloatKind && field.Kind() != protoreflect.DoubleKind {
			return
		}
		if rows[path] != "" {
			tested++
		}
		for _, number := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
			t.Run(fmt.Sprint(path, " ", number), func(t *testing.T) {
				b := set(t, path, number)
				if path == "vehicle.state.quantum_travel.eta_seconds" {
					wantSpeedInstead(t, full, b)
				}
				wantOnlyGone(t, full, b, rows[path])
			})
		}
		for _, number := range []float64{-1, 3.4e38} {
			t.Run(fmt.Sprint(path, " ", number), func(t *testing.T) { set(t, path, number) })
		}
		if strings.HasSuffix(path, ".max") && !strings.Contains(path, "g_meter") {
			for _, number := range []float64{0, -2} {
				t.Run(fmt.Sprint(path, " ", number), func(t *testing.T) {
					wantOnlyGone(t, full, set(t, path, number), rows[path])
				})
			}
		}
	})
	if tested != len(rows) {
		t.Errorf("%d of %d fields tested", tested, len(rows))
	}

	for _, number := range []int64{math.MinInt64, -1, math.MaxInt64} {
		t.Run(fmt.Sprint("credits ", number), func(t *testing.T) {
			f := busy()
			f.Actor.State.UecBalance = number
			b := newBoard(t)
			b.settle(f)
			wantOnlyGone(t, full, b, "value:credits")
		})
	}
	t.Run("crimestat", func(t *testing.T) {
		f := busy()
		f.Actor.State.CrimeStat = math.MaxUint32
		b := newBoard(t)
		b.settle(f)
		wantOnlyGone(t, full, b, "value:crimestat")
	})
}

func FuzzFrame(f *testing.F) {
	noShip, unknown := busy(), busy()
	noShip.Vehicle = nil
	unknown.Actor.State.Locomotion = 99
	oddTexts := busy()
	oddText := " \x1b" + strings.Repeat("é\n", 100)
	oddTexts.Vehicle.State.Name = oddText
	oddTexts.Actor.State.Location.Hierarchy[2].DisplayName = oddText
	oddTexts.Actor.State.TrackedContract.Details.CurrentObjective.Text = oddText
	for _, seed := range []*pb.TelemetryStreamResponse{
		frametest.Menu(), frametest.Loading(), frametest.OnFoot(), frametest.Pilot(), busy(), noShip, unknown,
		seat(gunner, mining), oddTexts, withEvents(withHealth(frametest.OnFoot(), 0), downedEvent, deadEvent),
	} {
		data, err := proto.Marshal(seed)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(data)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		var frame pb.TelemetryStreamResponse
		if proto.Unmarshal(data, &frame) != nil {
			return
		}
		b := newBoard(t)
		b.settle(&frame)
		b.wantPlausible()
		b.wantCleanTexts()
		b.settle(frametest.Pilot())
		b.wantSignals(map[string]bool{"pilot": true})
		b.settle(&frame)
		b.wantPlausible()
		b.wantCleanTexts()
		b.link(catalog.LinkOffline)
		b.wantOn()
		b.wantCleared()
	})
}

func wantSpeedInstead(t *testing.T, full, b *board) {
	t.Helper()
	b.wantText("speed_or_eta", "123 m/s")
	b.values["speed_or_eta"] = full.values["speed_or_eta"]
}
