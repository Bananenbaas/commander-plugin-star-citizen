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
	flightStateRows  = "signal:gear signal:landed signal:vtol "
	settingsRows     = "signal:decoupled signal:cruise "
	instrumentRows   = "signal:low_fuel value:fuel value:quantum_fuel value:speed value:altitude "
	annunciatorRows  = "signal:missile_warning signal:warning signal:caution "
	quantumRows      = "signal:quantum value:quantum_eta "
	flightRows       = flightStateRows + settingsRows + instrumentRows
	shipRows         = flightRows + annunciatorRows + quantumRows + "signal:shields signal:power signal:engines signal:weapons_power signal:lights signal:scm signal:doors_locked value:ship value:shields value:hull value:speed_or_eta "
	situationRows    = "signal:pilot value:situation "
	vitalsRows       = "signal:low_oxygen value:health value:oxygen value:hunger value:thirst value:body_temp "
	actorStateRows   = situationRows + "signal:armistice signal:crimestat value:location value:objective value:credits value:crimestat "
	everythingInPlay = "signal:in_game " + shipRows + vitalsRows + actorStateRows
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
		"vehicle":                                                shipRows,
		"vehicle.state":                                          shipRows,
		"vehicle.state.doors":                                    "signal:doors_locked",
		"vehicle.state.annunciators":                             annunciatorRows,
		"vehicle.state.flight":                                   flightRows,
		"vehicle.state.flight.state":                             flightStateRows,
		"vehicle.state.flight.settings":                          settingsRows,
		"vehicle.state.flight.settings.ifcs_coupled":             "signal:decoupled",
		"vehicle.state.flight.settings.ifcs_cruise_mode":         "signal:cruise",
		"vehicle.state.flight.instruments":                       instrumentRows,
		"vehicle.state.power":                                    "signal:shields signal:power signal:engines signal:weapons_power",
		"vehicle.state.shields":                                  "value:shields",
		"vehicle.state.master_mode":                              "signal:scm",
		"vehicle.state.quantum_travel":                           quantumRows,
		"actor":                                                  everythingInPlay,
		"actor.vitals":                                           vitalsRows,
		"actor.vitals.health":                                    "value:health",
		"actor.vitals.oxygen":                                    "signal:low_oxygen value:oxygen",
		"actor.vitals.hunger":                                    "value:hunger",
		"actor.vitals.thirst":                                    "value:thirst",
		"actor.vitals.body_temperature":                          "value:body_temp",
		"actor.state":                                            shipRows + actorStateRows,
		"actor.state.location":                                   "signal:armistice value:location",
		"actor.state.location.hierarchy":                         "value:location",
		"actor.state.tracked_contract":                           "value:objective",
		"actor.state.tracked_contract.details":                   "value:objective",
		"actor.state.tracked_contract.details.current_objective": "value:objective",
		"game": everythingInPlay,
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
			wantOnlyGone(t, full, b, want[path])
		})
	}
}

func TestMissingNumbers(t *testing.T) {
	f := busy()
	f.Vehicle.State.Health = nil
	f.Vehicle.State.Flight.Instruments.QuantumFuel = nil
	f.Vehicle.State.QuantumTravel.EtaSeconds = nil
	full, b := newBoard(t), newBoard(t)
	full.settle(busy())
	b.settle(f)
	wantSpeedInstead(t, full, b)
	wantOnlyGone(t, full, b, "value:hull value:quantum_fuel value:quantum_eta")
}

func TestUnknownEnumNumbers(t *testing.T) {
	full := newBoard(t)
	full.settle(busy())
	want := map[string]string{
		"vehicle.state.doors.lock_state":     "signal:doors_locked",
		"vehicle.state.annunciators.pwr":     "signal:caution",
		"vehicle.state.annunciators.misl":    "signal:missile_warning signal:warning",
		"vehicle.state.flight.state.gear":    "signal:gear",
		"vehicle.state.flight.state.vtol":    "signal:vtol",
		"vehicle.state.master_mode.mode":     "signal:scm",
		"vehicle.state.quantum_travel.state": quantumRows,
		"actor.state.locomotion":             situationRows + shipRows,
		"actor.state.crew_role":              situationRows,
		"game.state":                         everythingInPlay,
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
	if tested < len(want) {
		t.Errorf("only %d enum fields", tested)
	}
}

var plausible = map[string]*regexp.Regexp{
	"shields":      regexp.MustCompile(`^(\d\d?%|100%|off)?$`),
	"hull":         percentage,
	"fuel":         percentage,
	"quantum_fuel": percentage,
	"quantum_eta":  regexp.MustCompile(`^(\d\d?:[0-5]\d)?$`),
	"speed":        regexp.MustCompile(`^(\d{1,4} m/s|\d{1,3}(,\d{3})? km/s)?$`),
	"speed_or_eta": regexp.MustCompile(`^(QT \d\d?:[0-5]\d|\d{1,4} m/s|\d{1,3}(,\d{3})? km/s)?$`),
	"altitude":     regexp.MustCompile(`^(\d{1,4} m|\d{2,4}\.\d km)?$`),
	"health":       percentage,
	"oxygen":       percentage,
	"hunger":       percentage,
	"thirst":       percentage,
	"body_temp":    regexp.MustCompile(`^(\d{1,3} °C)?$`),
	"credits":      regexp.MustCompile(`^(\d{1,3}(,\d{3}){0,3})?$`),
	"crimestat":    regexp.MustCompile(`^\d?$`),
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
	for _, id := range []string{"ship", "location", "objective"} {
		text := b.values[id].Text
		if utf8.RuneCountInString(text) > protocol.MaxText || !utf8.ValidString(text) || strings.ContainsFunc(text, unicode.IsControl) {
			b.t.Errorf("value %s = %q", id, text)
		}
	}
}

func TestBadNumbers(t *testing.T) {
	rows := map[string]string{
		"vehicle.state.health":                            "value:hull",
		"vehicle.state.shields.level":                     "value:shields",
		"vehicle.state.flight.instruments.speed":          "value:speed",
		"vehicle.state.flight.instruments.hydrogen_fuel":  "value:fuel signal:low_fuel",
		"vehicle.state.flight.instruments.quantum_fuel":   "value:quantum_fuel",
		"vehicle.state.flight.instruments.radar_altitude": "value:altitude",
		"vehicle.state.quantum_travel.eta_seconds":        "value:quantum_eta",
		"actor.vitals.health.current":                     "value:health",
		"actor.vitals.health.max":                         "value:health",
		"actor.vitals.oxygen.current":                     "value:oxygen signal:low_oxygen",
		"actor.vitals.oxygen.max":                         "value:oxygen signal:low_oxygen",
		"actor.vitals.hunger.current":                     "value:hunger",
		"actor.vitals.hunger.max":                         "value:hunger",
		"actor.vitals.thirst.current":                     "value:thirst",
		"actor.vitals.thirst.max":                         "value:thirst",
		"actor.vitals.body_temperature.current":           "value:body_temp",
		"actor.vitals.body_temperature.max":               "value:body_temp",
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
		if strings.HasSuffix(path, ".max") {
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
