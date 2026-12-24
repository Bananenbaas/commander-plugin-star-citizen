package catalog_test

import (
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/Bananenbaas/commander-plugins/protocol"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/frametest"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
)

const hold = 500 * time.Millisecond

var situations = []protocol.Entry{
	{ID: "mining", Name: "Mining"},
	{ID: "salvage", Name: "Salvage"},
	{ID: "scanning", Name: "Scanning"},
	{ID: "gunner", Name: "Gunner seat"},
	{ID: "pilot", Name: "Pilot seat"},
	{ID: "crew", Name: "Crew seat"},
	{ID: "on_foot", Name: "On foot or EVA"},
}

var states = []protocol.Entry{
	{ID: "in_game", Name: "In the game"},
	{ID: "gear", Name: "Landing gear down"},
	{ID: "shields", Name: "Shields on"},
	{ID: "quantum", Name: "Quantum drive busy"},
	{ID: "quantum_ready", Name: "Quantum drive ready"},
	{ID: "lights", Name: "Ship lights on"},
	{ID: "power", Name: "Ship power on"},
	{ID: "engines", Name: "Engines on"},
	{ID: "weapons_power", Name: "Weapons powered"},
	{ID: "landed", Name: "Landed"},
	{ID: "vtol", Name: "VTOL on"},
	{ID: "decoupled", Name: "Decoupled"},
	{ID: "cruise", Name: "Cruise control"},
	{ID: "scm", Name: "SCM mode"},
	{ID: "nav", Name: "NAV mode"},
	{ID: "doors_locked", Name: "Doors locked"},
	{ID: "missile_warning", Name: "Missile warning"},
	{ID: "warning", Name: "Major warning"},
	{ID: "caution", Name: "Caution"},
	{ID: "armistice", Name: "Armistice zone"},
	{ID: "crimestat", Name: "CrimeStat"},
	{ID: "downed", Name: "Downed"},
	{ID: "dead", Name: "Dead"},
	{ID: "low_oxygen", Name: "Oxygen low"},
	{ID: "low_fuel", Name: "Fuel low"},
}

var values = []protocol.Entry{
	{ID: "status", Name: "Connection"},
	{ID: "situation", Name: "Situation"},
	{ID: "ship", Name: "Ship"},
	{ID: "shields", Name: "Shields"},
	{ID: "hull", Name: "Hull"},
	{ID: "fuel", Name: "Fuel"},
	{ID: "quantum_fuel", Name: "Quantum fuel"},
	{ID: "quantum_eta", Name: "Quantum ETA"},
	{ID: "speed", Name: "Speed"},
	{ID: "altitude", Name: "Altitude"},
	{ID: "health", Name: "Health"},
	{ID: "oxygen", Name: "Oxygen"},
	{ID: "hunger", Name: "Food"},
	{ID: "thirst", Name: "Drink"},
	{ID: "body_temp", Name: "Body temperature"},
	{ID: "location", Name: "Location"},
	{ID: "objective", Name: "Mission objective"},
	{ID: "credits", Name: "aUEC"},
	{ID: "crimestat", Name: "CrimeStat"},
}

func TestHello(t *testing.T) {
	h := catalog.New().Hello()
	if want := slices.Concat(situations, states); !slices.Equal(h.Signals, want) {
		t.Errorf("signals:\n%v\nwant:\n%v", h.Signals, want)
	}
	if !slices.Equal(h.Values, values) {
		t.Errorf("values:\n%v\nwant:\n%v", h.Values, values)
	}
}

// board shows what Commander knows: the last of every value and signal. It
// fails the test when a change breaks a rule that always holds.
type board struct {
	t       testing.TB
	c       *catalog.Catalog
	now     time.Time
	values  map[string]protocol.Value
	signals map[string]bool
}

func newBoard(t testing.TB) *board {
	return &board{
		t: t, c: catalog.New(), now: time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC),
		values: map[string]protocol.Value{}, signals: map[string]bool{},
	}
}

func (b *board) frame(f *pb.TelemetryStreamResponse) catalog.Change {
	b.t.Helper()
	return b.apply(b.c.Frame(f, b.now))
}

func (b *board) link(l catalog.Link) catalog.Change {
	b.t.Helper()
	return b.apply(b.c.Link(l, b.now))
}

func (b *board) tick() catalog.Change {
	b.t.Helper()
	return b.apply(b.c.Tick(b.now))
}

func (b *board) wait(d time.Duration) { b.now = b.now.Add(d) }

// settle shows f until its situation is on.
func (b *board) settle(f *pb.TelemetryStreamResponse) {
	b.t.Helper()
	b.frame(f)
	b.wait(hold)
	b.frame(f)
}

func (b *board) apply(ch catalog.Change) catalog.Change {
	b.t.Helper()
	first := len(b.values) == 0
	status := b.values["status"]
	for _, s := range ch.Signals {
		if on, known := b.signals[s.ID]; known && on == s.On {
			b.t.Errorf("signal %s sent again without a change", s.ID)
		}
		b.signals[s.ID] = s.On
	}
	for _, v := range ch.Values {
		if old, known := b.values[v.ID]; known && old == v {
			b.t.Errorf("value %s sent again without a change", v.ID)
		}
		b.values[v.ID] = v
	}
	if first && (len(ch.Signals) != len(situations)+len(states) || len(ch.Values) != len(values)) {
		b.t.Errorf("first change has %d signals and %d values", len(ch.Signals), len(ch.Values))
	}
	for _, e := range slices.Concat(situations, states) {
		if _, ok := b.signals[e.ID]; !ok {
			b.t.Errorf("signal %s was never sent", e.ID)
		}
	}
	for _, e := range values {
		if _, ok := b.values[e.ID]; !ok {
			b.t.Errorf("value %s was never sent", e.ID)
		}
	}
	if len(b.signals) != len(situations)+len(states) || len(b.values) != len(values) {
		b.t.Error("an id that is not in the hello was sent")
	}
	if ch.Empty() != (len(ch.Signals)+len(ch.Values) == 0) {
		b.t.Error("Empty is wrong")
	}
	if b.values["status"] != status && !ch.Urgent {
		b.t.Error("a new status is not urgent")
	}
	on := []string{""} // no situation has no name
	for _, e := range situations {
		if b.signals[e.ID] {
			on = append(on, e.Name)
		}
	}
	if len(on) > 2 {
		b.t.Errorf("more than one situation is on: %q", on)
	}
	if got := b.values["situation"].Text; got != on[len(on)-1] {
		b.t.Errorf("situation = %q while the signals say %q", got, on)
	}
	return ch
}

func (b *board) wantSignals(want map[string]bool) {
	b.t.Helper()
	for id, on := range want {
		if got, known := b.signals[id]; !known || got != on {
			b.t.Errorf("signal %s = %v (known: %v), want %v", id, got, known, on)
		}
	}
}

func (b *board) wantText(id, want string) {
	b.t.Helper()
	if got, known := b.values[id]; !known || got.Text != want {
		b.t.Errorf("value %s = %q (known: %v), want %q", id, got.Text, known, want)
	}
}

func (b *board) wantValue(id, text, color string) {
	b.t.Helper()
	if got, want := b.values[id], (protocol.Value{ID: id, Text: text, Color: color}); got != want {
		b.t.Errorf("value %s = %+v, want %+v", id, got, want)
	}
}

// wantOn checks that these signals are on and no other.
func (b *board) wantOn(want ...string) {
	b.t.Helper()
	var got []string
	for id, on := range b.signals {
		if on {
			got = append(got, id)
		}
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		b.t.Errorf("signals on: %v, want %v", got, want)
	}
}

// wantCleared checks that no value but status has a text or a color.
func (b *board) wantCleared() {
	b.t.Helper()
	for id, v := range b.values {
		if id != "status" && v != (protocol.Value{ID: id}) {
			b.t.Errorf("value %s = %+v, want it empty", id, v)
		}
	}
}

// Short names for what these tests use most.
const (
	seated = pb.ActorLocomotionState_ACTOR_LOCOMOTION_STATE_SEATED
	onFoot = pb.ActorLocomotionState_ACTOR_LOCOMOTION_STATE_ON_FOOT
	eva    = pb.ActorLocomotionState_ACTOR_LOCOMOTION_STATE_EVA

	pilot  = pb.ActorCrewRole_ACTOR_CREW_ROLE_PILOT
	gunner = pb.ActorCrewRole_ACTOR_CREW_ROLE_GUNNER
	crew   = pb.ActorCrewRole_ACTOR_CREW_ROLE_CREW
	noRole = pb.ActorCrewRole_ACTOR_CREW_ROLE_UNSPECIFIED

	noMode   = pb.ActorOperatorMode_ACTOR_OPERATOR_MODE_UNSPECIFIED
	flight   = pb.ActorOperatorMode_ACTOR_OPERATOR_MODE_FLIGHT
	mining   = pb.ActorOperatorMode_ACTOR_OPERATOR_MODE_MINING
	salvage  = pb.ActorOperatorMode_ACTOR_OPERATOR_MODE_SALVAGE
	scanning = pb.ActorOperatorMode_ACTOR_OPERATOR_MODE_SCANNING
)

func seat(role pb.ActorCrewRole, mode pb.ActorOperatorMode) *pb.TelemetryStreamResponse {
	f := frametest.Pilot()
	f.Actor.State.CrewRole = role
	f.Actor.State.OperatorMode = mode.Enum()
	return f
}

// busy is a pilot's frame in which as many rows as possible are on or filled.
func busy() *pb.TelemetryStreamResponse {
	f := frametest.Pilot()
	ship := f.Vehicle.State
	ship.LightsEnabled = true
	ship.Doors.LockState = pb.VehicleDoorState_DOOR_LOCK_STATE_LOCKED
	ship.Annunciators.Pwr = pb.VehicleAnnunciator_ANNUNCIATOR_STATE_MINOR_ON
	ship.Annunciators.Misl = pb.VehicleAnnunciator_ANNUNCIATOR_STATE_MAJOR_FLASHING
	ship.Power.Weapons = true
	ship.Flight.State.Vtol = pb.VehicleComponentDeploymentState_VEHICLE_COMPONENT_DEPLOYMENT_STATE_DEPLOYED.Enum()
	ship.Flight.Settings.IfcsCoupled.Active = false
	ship.Flight.Settings.IfcsCruiseMode.Active = true
	ship.Flight.Instruments.HydrogenFuel = 0.15
	ship.Flight.Instruments.Speed = 123
	ship.Flight.Instruments.RadarAltitude = 850
	ship.QuantumTravel = &pb.VehicleQuantumTravel{
		State:              pb.QuantumTravelState_QUANTUM_TRAVEL_STATE_TRAVELING,
		SpoolRatio:         1,
		CalibrationRatio:   1,
		Destination:        &pb.LocationName{Id: "moon", DisplayName: "Test Moon"},
		EtaSeconds:         proto.Float32(75),
		RemainingDistanceM: proto.Float64(5e9),
	}
	f.Actor.Vitals.Oxygen.Current = 20
	f.Actor.State.CrimeStat = 2
	f.Actor.State.Location.ArmisticeZone = true
	return f
}

func TestFirstChangeHasEverything(t *testing.T) {
	first := map[string]func(*board) catalog.Change{
		"frame": func(b *board) catalog.Change { return b.frame(frametest.Pilot()) },
		"menu":  func(b *board) catalog.Change { return b.frame(frametest.Menu()) },
		"nil":   func(b *board) catalog.Change { return b.frame(nil) },
		"link":  func(b *board) catalog.Change { return b.link(catalog.LinkOffline) },
		"tick":  func(b *board) catalog.Change { return b.tick() },
	}
	for name, call := range first {
		t.Run(name, func(t *testing.T) {
			// The board checks that everything is there.
			if ch := call(newBoard(t)); !ch.Urgent {
				t.Error("the first change is not urgent")
			}
		})
	}
}

func TestUnchangedFrameIsEmpty(t *testing.T) {
	b := newBoard(t)
	b.settle(busy())
	for range 3 {
		b.wait(50 * time.Millisecond)
		if ch := b.frame(busy()); !ch.Empty() || ch.Urgent {
			t.Errorf("change = %+v, want nothing", ch)
		}
		if ch := b.tick(); !ch.Empty() || ch.Urgent {
			t.Errorf("change of a tick = %+v, want nothing", ch)
		}
	}
}

func TestOnlyDifferencesAreSent(t *testing.T) {
	b := newBoard(t)
	b.settle(frametest.Pilot())
	f := frametest.Pilot()
	f.Vehicle.State.LightsEnabled = true
	f.Vehicle.State.Flight.Instruments.Speed = 12
	ch := b.frame(f)
	if !slices.Equal(ch.Signals, []protocol.Signal{{ID: "lights", On: true}}) ||
		!slices.Equal(ch.Values, []protocol.Value{{ID: "speed", Text: "12 m/s"}}) || ch.Urgent {
		t.Errorf("change = %+v, want lights and speed, not urgent", ch)
	}
}

// Everything the texts show of an ordinary frame.
func TestPilotFrame(t *testing.T) {
	const green = "#30E070"
	b := newBoard(t)
	b.settle(frametest.Pilot())
	b.wantOn("pilot", "in_game", "gear", "shields", "quantum_ready", "power", "engines", "landed", "scm")
	for _, v := range []protocol.Value{
		{ID: "status", Text: "In game"},
		{ID: "situation", Text: "Pilot seat"},
		{ID: "ship", Text: "Prospector"},
		{ID: "shields", Text: "82%", Color: green},
		{ID: "hull", Text: "97%", Color: green},
		{ID: "fuel", Text: "74%", Color: green},
		{ID: "quantum_fuel", Text: "61%"},
		{ID: "quantum_eta"},
		{ID: "speed", Text: "0 m/s"},
		{ID: "altitude", Text: "4 m"},
		{ID: "health", Text: "100%", Color: green},
		{ID: "oxygen", Text: "98%", Color: green},
		{ID: "hunger", Text: "64%"},
		{ID: "thirst", Text: "57%"},
		{ID: "body_temp", Text: "37 °C"},
		{ID: "location", Text: "Test City"},
		{ID: "objective", Text: "Deliver 3/5 boxes"},
		{ID: "credits", Text: "1,234,567"},
		{ID: "crimestat", Text: "0"},
	} {
		b.wantValue(v.ID, v.Text, v.Color)
	}
}

func TestStatus(t *testing.T) {
	paused := frametest.Pilot()
	paused.Game.MenuOpen = true
	noGame := frametest.Pilot()
	noGame.Game = nil
	unknown := frametest.Pilot()
	unknown.Game.State = 99
	noActor := frametest.Pilot()
	noActor.Actor = nil
	for _, tt := range []struct {
		name   string
		f      *pb.TelemetryStreamResponse
		status string
		inGame bool
	}{
		{"menu", frametest.Menu(), "Menu", false},
		{"loading", frametest.Loading(), "Loading", false},
		{"on foot", frametest.OnFoot(), "In game", true},
		{"pilot", frametest.Pilot(), "In game", true},
		{"pause menu", paused, "In game", true},
		{"no actor", noActor, "In game", false},
		{"no game", noGame, "Connected", false},
		{"unknown state", unknown, "Connected", false},
		{"nil", nil, "Connected", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			b := newBoard(t)
			b.settle(tt.f)
			b.wantText("status", tt.status)
			b.wantSignals(map[string]bool{"in_game": tt.inGame})
			if !tt.inGame {
				b.wantOn()
				b.wantCleared()
			}
		})
	}
}

// A player and a ship can still be in the frame while the game loads.
func TestOutOfPlayIsEmpty(t *testing.T) {
	for _, state := range []pb.GameState{
		pb.GameState_GAME_STATE_LOADING, pb.GameState_GAME_STATE_FRONT_END, pb.GameState_GAME_STATE_UNSPECIFIED,
	} {
		b := newBoard(t)
		b.settle(busy())
		f := busy()
		f.Game.State = state
		b.frame(f)
		b.wantOn()
		b.wantCleared()
	}
}

func TestSituationHold(t *testing.T) {
	b := newBoard(t)
	b.frame(frametest.Pilot())
	b.wantSignals(map[string]bool{"pilot": false})
	b.wait(400 * time.Millisecond)
	b.frame(frametest.Pilot())
	b.wantSignals(map[string]bool{"pilot": false})
	b.wait(99 * time.Millisecond)
	b.tick()
	b.wantSignals(map[string]bool{"pilot": false})
	b.wait(time.Millisecond)
	b.frame(frametest.Pilot())
	b.wantSignals(map[string]bool{"pilot": true})
}

func TestTickEndsTheHold(t *testing.T) {
	b := newBoard(t)
	b.frame(frametest.Pilot())
	b.wait(400 * time.Millisecond)
	if ch := b.tick(); !ch.Empty() {
		t.Errorf("change after 400 ms = %+v, want nothing", ch)
	}
	b.wait(100 * time.Millisecond)
	ch := b.tick()
	if !slices.Equal(ch.Signals, []protocol.Signal{{ID: "pilot", On: true}}) ||
		!slices.Equal(ch.Values, []protocol.Value{{ID: "situation", Text: "Pilot seat"}}) {
		t.Errorf("change after 500 ms = %+v, want the pilot's seat", ch)
	}
}

// A mode that is cycled through quickly never shows, and the time it was seen
// does not add up.
func TestSituationMustBeSeenContinuously(t *testing.T) {
	b := newBoard(t)
	b.settle(frametest.Pilot())
	for range 5 {
		b.frame(seat(pilot, mining))
		b.wait(300 * time.Millisecond)
		b.frame(seat(pilot, mining))
		b.wantSignals(map[string]bool{"pilot": true, "mining": false})
		b.wait(50 * time.Millisecond)
		b.frame(frametest.Pilot())
		b.wantSignals(map[string]bool{"pilot": true, "mining": false})
	}
	b.frame(seat(pilot, mining))
	b.wait(300 * time.Millisecond)
	b.frame(seat(pilot, salvage))
	b.wait(300 * time.Millisecond)
	b.frame(seat(pilot, salvage))
	b.wantSignals(map[string]bool{"pilot": true, "mining": false, "salvage": false})
	b.wait(200 * time.Millisecond)
	b.frame(seat(pilot, salvage))
	b.wantSignals(map[string]bool{"pilot": false, "mining": false, "salvage": true})
}

func TestClockGoingBackDoesNotStretchTheHold(t *testing.T) {
	show := func(b *board) { b.frame(frametest.Pilot()) }
	tick := func(b *board) { b.tick() }
	for name, look := range map[string]func(*board){"frames": show, "ticks": tick} {
		t.Run(name, func(t *testing.T) {
			b := newBoard(t)
			b.frame(frametest.Pilot())
			b.wait(-time.Hour)
			look(b)
			b.wantSignals(map[string]bool{"pilot": false})
			b.wait(499 * time.Millisecond)
			look(b)
			b.wantSignals(map[string]bool{"pilot": false})
			b.wait(time.Millisecond)
			look(b)
			b.wantSignals(map[string]bool{"pilot": true})
		})
	}
}

func TestSituationOrder(t *testing.T) {
	walking := func(l pb.ActorLocomotionState) *pb.TelemetryStreamResponse {
		f := frametest.OnFoot()
		f.Actor.State.Locomotion = l
		return f
	}
	stale := walking(onFoot) // seat fields left over from before
	stale.Actor.State.CrewRole = pilot
	stale.Actor.State.OperatorMode = mining.Enum()
	for _, tt := range []struct {
		name string
		f    *pb.TelemetryStreamResponse
		want string
	}{
		{"pilot mining", seat(pilot, mining), "mining"},
		{"pilot salvaging", seat(pilot, salvage), "salvage"},
		{"pilot scanning", seat(pilot, scanning), "scanning"},
		{"gunner mining", seat(gunner, mining), "mining"},
		{"gunner scanning", seat(gunner, scanning), "scanning"},
		{"crew mining", seat(crew, mining), "mining"},
		{"crew salvaging", seat(crew, salvage), "salvage"},
		{"no role, mining", seat(noRole, mining), "mining"},
		{"pilot flying", seat(pilot, flight), "pilot"},
		{"pilot without a mode", seat(pilot, noMode), "pilot"},
		{"gunner", seat(gunner, flight), "gunner"},
		{"crew", seat(crew, flight), "crew"},
		{"on foot", walking(onFoot), "on_foot"},
		{"EVA", walking(eva), "on_foot"},
		{"on foot with seat fields", stale, "on_foot"},
		{"unknown locomotion", walking(99), ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			b := newBoard(t)
			b.settle(tt.f)
			for _, e := range situations {
				b.wantSignals(map[string]bool{e.ID: e.ID == tt.want})
			}
		})
	}
}

func TestSwitching(t *testing.T) {
	b := newBoard(t)
	before := ""
	for _, step := range []struct {
		f    *pb.TelemetryStreamResponse
		want string
	}{
		{frametest.Pilot(), "pilot"},
		{seat(pilot, mining), "mining"},
		{frametest.OnFoot(), "on_foot"},
	} {
		for ms := 0; ms <= 600; ms += 50 {
			b.frame(step.f)
			want := before
			if ms >= 500 {
				want = step.want
			}
			for _, e := range situations {
				b.wantSignals(map[string]bool{e.ID: e.ID == want})
			}
			b.wait(50 * time.Millisecond)
		}
		before = step.want
	}
}

func TestMainMenuIsImmediate(t *testing.T) {
	for name, f := range map[string]*pb.TelemetryStreamResponse{
		"menu": frametest.Menu(), "loading": frametest.Loading(),
	} {
		t.Run(name, func(t *testing.T) {
			b := newBoard(t)
			b.settle(frametest.Pilot())
			b.frame(f)
			b.wantOn()
			b.wait(time.Second)
			b.tick()
			b.wantOn()
		})
	}
}

func TestPauseMenuKeepsSituation(t *testing.T) {
	b := newBoard(t)
	b.settle(frametest.Pilot())
	f := frametest.Pilot()
	f.Game.MenuOpen = true
	if ch := b.frame(f); !ch.Empty() {
		t.Errorf("change = %+v, want nothing", ch)
	}
	b.wantSignals(map[string]bool{"pilot": true})
}

func TestSeatWithoutRoleIsNoSituation(t *testing.T) {
	b := newBoard(t)
	b.settle(frametest.Pilot())
	b.frame(seat(noRole, noMode))
	for _, e := range situations {
		b.wantSignals(map[string]bool{e.ID: false})
	}
	b.wantSignals(map[string]bool{"in_game": true})
}

func TestLeaveShip(t *testing.T) {
	b := newBoard(t)
	b.settle(frametest.Pilot())
	b.wantSignals(map[string]bool{"gear": true, "shields": true})
	b.frame(frametest.OnFoot())
	b.wantOn("pilot", "in_game")
	b.wantValue("ship", "", "")
	b.wantValue("fuel", "", "")
	b.wait(499 * time.Millisecond)
	b.frame(frametest.OnFoot())
	b.wantOn("pilot", "in_game")
	b.wait(time.Millisecond)
	b.frame(frametest.OnFoot())
	b.wantOn("on_foot", "in_game")
}

func TestVehicleWhileOnFootIsOff(t *testing.T) {
	b := newBoard(t)
	f := frametest.OnFoot()
	f.Vehicle = busy().Vehicle
	b.settle(f)
	b.wantOn("on_foot", "in_game")
	for _, id := range []string{"ship", "shields", "hull", "fuel", "quantum_fuel", "quantum_eta", "speed", "altitude"} {
		b.wantValue(id, "", "")
	}
}

// Each signal follows its own field and nothing else does.
func TestStateSignals(t *testing.T) {
	for _, tt := range []struct {
		id  string
		set func(ship *pb.VehicleState, actor *pb.ActorState)
	}{
		{"shields", func(s *pb.VehicleState, _ *pb.ActorState) { s.Power.ShieldGenerators = true }},
		{"power", func(s *pb.VehicleState, _ *pb.ActorState) { s.Power.Powerplants = true }},
		{"engines", func(s *pb.VehicleState, _ *pb.ActorState) { s.Power.Engines = true }},
		{"weapons_power", func(s *pb.VehicleState, _ *pb.ActorState) { s.Power.Weapons = true }},
		{"", func(s *pb.VehicleState, _ *pb.ActorState) {
			s.Power.Coolers, s.Power.LifeSupport, s.Power.GravityGenerators = true, true, true
			s.Power.Sensors, s.Power.ShieldEmitters = true, true
		}},
		{"lights", func(s *pb.VehicleState, _ *pb.ActorState) { s.LightsEnabled = true }},
		{"landed", func(s *pb.VehicleState, _ *pb.ActorState) { s.Flight.State.IsLanded = true }},
		{"decoupled", func(s *pb.VehicleState, _ *pb.ActorState) {
			s.Flight.Settings.IfcsCoupled = &pb.Availability{Enabled: true}
		}},
		{"", func(s *pb.VehicleState, _ *pb.ActorState) {
			s.Flight.Settings.IfcsCoupled = &pb.Availability{Enabled: true, Active: true}
		}},
		{"", func(s *pb.VehicleState, _ *pb.ActorState) { s.Flight.Settings.IfcsCoupled = &pb.Availability{} }},
		{"cruise", func(s *pb.VehicleState, _ *pb.ActorState) {
			s.Flight.Settings.IfcsCruiseMode = &pb.Availability{Enabled: true, Active: true}
		}},
		{"", func(s *pb.VehicleState, _ *pb.ActorState) {
			s.Flight.Settings.IfcsCruiseMode = &pb.Availability{Enabled: true}
		}},
		{"scm", func(s *pb.VehicleState, _ *pb.ActorState) {
			s.MasterMode.Mode = pb.VehicleMasterMode_VEHICLE_MASTER_MODE_SCM
		}},
		{"nav", func(s *pb.VehicleState, _ *pb.ActorState) {
			s.MasterMode.Mode = pb.VehicleMasterMode_VEHICLE_MASTER_MODE_NAVIGATION
		}},
		{"", func(s *pb.VehicleState, _ *pb.ActorState) {
			s.MasterMode.Mode = pb.VehicleMasterMode_VEHICLE_MASTER_MODE_STEALTH
		}},
		{"doors_locked", func(s *pb.VehicleState, _ *pb.ActorState) {
			s.Doors.LockState = pb.VehicleDoorState_DOOR_LOCK_STATE_LOCKED
		}},
		{"", func(s *pb.VehicleState, _ *pb.ActorState) {
			s.Doors.LockState = pb.VehicleDoorState_DOOR_LOCK_STATE_UNLOCKED
			s.Doors.OpenState = pb.VehicleDoorState_DOOR_OPEN_STATE_CLOSED
		}},
		{"armistice", func(_ *pb.VehicleState, a *pb.ActorState) { a.Location.ArmisticeZone = true }},
		{"crimestat", func(_ *pb.VehicleState, a *pb.ActorState) { a.CrimeStat = 1 }},
	} {
		f := frametest.Pilot()
		f.Vehicle.State = &pb.VehicleState{
			Doors: &pb.VehicleDoorState{}, Power: &pb.VehiclePowerState{}, MasterMode: &pb.VehicleMasterModeState{},
			Flight: &pb.VehicleFlight{State: &pb.VehicleFlightState{}, Settings: &pb.VehicleFlightSettings{}},
		}
		tt.set(f.Vehicle.State, f.Actor.State)
		b := newBoard(t)
		b.settle(f)
		want := []string{"pilot", "in_game"}
		if tt.id != "" {
			want = append(want, tt.id)
		}
		b.wantOn(want...)
	}
}

var deployment = map[pb.VehicleComponentDeploymentState]bool{
	pb.VehicleComponentDeploymentState_VEHICLE_COMPONENT_DEPLOYMENT_STATE_UNSPECIFIED: false,
	pb.VehicleComponentDeploymentState_VEHICLE_COMPONENT_DEPLOYMENT_STATE_RETRACTED:   false,
	pb.VehicleComponentDeploymentState_VEHICLE_COMPONENT_DEPLOYMENT_STATE_DEPLOYING:   true,
	pb.VehicleComponentDeploymentState_VEHICLE_COMPONENT_DEPLOYMENT_STATE_DEPLOYED:    true,
	pb.VehicleComponentDeploymentState_VEHICLE_COMPONENT_DEPLOYMENT_STATE_RETRACTING:  false,
	99: false,
}

func TestGear(t *testing.T) {
	for state, on := range deployment {
		f := frametest.Pilot()
		f.Vehicle.State.Flight.State.Gear = state.Enum()
		b := newBoard(t)
		b.frame(f)
		b.wantSignals(map[string]bool{"gear": on, "vtol": false})

		f = frametest.Pilot()
		f.Vehicle.State.Flight.State.Gear = nil
		f.Vehicle.State.Flight.State.Vtol = state.Enum()
		b.frame(f)
		b.wantSignals(map[string]bool{"gear": false, "vtol": on})
	}
}

func TestQuantum(t *testing.T) {
	for state, want := range map[pb.QuantumTravelState]struct {
		busy, ready bool
		eta         string
	}{
		pb.QuantumTravelState_QUANTUM_TRAVEL_STATE_UNSPECIFIED: {},
		pb.QuantumTravelState_QUANTUM_TRAVEL_STATE_OFF:         {},
		pb.QuantumTravelState_QUANTUM_TRAVEL_STATE_IDLE:        {ready: true},
		pb.QuantumTravelState_QUANTUM_TRAVEL_STATE_ALIGNING:    {busy: true},
		pb.QuantumTravelState_QUANTUM_TRAVEL_STATE_TRAVELING:   {busy: true, eta: "1:15"},
		pb.QuantumTravelState_QUANTUM_TRAVEL_STATE_COOLDOWN:    {},
		99: {},
	} {
		f := frametest.Pilot()
		f.Vehicle.State.QuantumTravel = &pb.VehicleQuantumTravel{State: state, EtaSeconds: proto.Float32(75)}
		b := newBoard(t)
		b.frame(f)
		b.wantSignals(map[string]bool{"quantum": want.busy, "quantum_ready": want.ready})
		b.wantText("quantum_eta", want.eta)
	}
}

func TestWarningAndCaution(t *testing.T) {
	panel := (&pb.VehicleAnnunciator{}).ProtoReflect().Descriptor().Fields()
	for state, want := range map[pb.VehicleAnnunciator_AnnunciatorState]struct{ minor, major bool }{
		pb.VehicleAnnunciator_ANNUNCIATOR_STATE_UNSPECIFIED:    {},
		pb.VehicleAnnunciator_ANNUNCIATOR_STATE_NOMINAL:        {},
		pb.VehicleAnnunciator_ANNUNCIATOR_STATE_OFF:            {},
		pb.VehicleAnnunciator_ANNUNCIATOR_STATE_MINOR_FLASHING: {minor: true},
		pb.VehicleAnnunciator_ANNUNCIATOR_STATE_MINOR_ON:       {minor: true},
		pb.VehicleAnnunciator_ANNUNCIATOR_STATE_MAJOR_FLASHING: {major: true},
		pb.VehicleAnnunciator_ANNUNCIATOR_STATE_MAJOR_ON:       {major: true},
		99: {},
	} {
		for i := range panel.Len() {
			f := frametest.Pilot()
			f.Vehicle.State.Annunciators.ProtoReflect().Set(panel.Get(i), protoreflect.ValueOfEnum(state.Number()))
			b := newBoard(t)
			b.frame(f)
			b.wantSignals(map[string]bool{
				"caution":         want.minor,
				"warning":         want.major,
				"missile_warning": panel.Get(i).Name() == "misl" && (want.minor || want.major),
			})
		}
	}
}

func TestLowOxygen(t *testing.T) {
	for _, tt := range []struct {
		oxygen *pb.Gauge
		on     bool
	}{
		{&pb.Gauge{Current: 98, Max: 100}, false},
		{&pb.Gauge{Current: 30, Max: 100}, false},
		{&pb.Gauge{Current: 29.9, Max: 100}, true},
		{&pb.Gauge{Current: 0, Max: 100}, true},
		{&pb.Gauge{Current: 15, Max: 50}, false},
		{&pb.Gauge{Current: 14, Max: 50}, true},
		{&pb.Gauge{Current: 0, Max: 0}, false},
		{nil, false},
	} {
		f := frametest.OnFoot()
		f.Actor.Vitals.Oxygen = tt.oxygen
		b := newBoard(t)
		b.frame(f)
		b.wantSignals(map[string]bool{"low_oxygen": tt.on})
	}
}

func TestLink(t *testing.T) {
	for _, tt := range []struct {
		link   catalog.Link
		status string
	}{
		{catalog.LinkOffline, "Offline"},
		{catalog.LinkConnected, "Connected"},
		{catalog.LinkNoPassphrase, "No passphrase"},
		{catalog.LinkWrongPassphrase, "Wrong passphrase"},
		{catalog.LinkStale, "No data"},
	} {
		t.Run(tt.status, func(t *testing.T) {
			b := newBoard(t)
			b.link(tt.link)
			b.wantText("status", tt.status)
			b.wantOn()
			b.wantCleared()

			b = newBoard(t)
			b.settle(busy())
			signals, texts := maps.Clone(b.signals), maps.Clone(b.values)
			if ch := b.link(tt.link); !ch.Urgent {
				t.Error("a link change is not urgent")
			}
			b.wantText("status", tt.status)
			if tt.link == catalog.LinkConnected {
				texts["status"] = b.values["status"]
				if !maps.Equal(b.signals, signals) || !maps.Equal(b.values, texts) {
					t.Error("being connected changed more than the status")
				}
			} else {
				b.wantOn()
				b.wantCleared()
			}
			if ch := b.link(tt.link); !ch.Empty() || ch.Urgent {
				t.Errorf("the same link again = %+v, want nothing", ch)
			}
			b.wait(time.Second)
			if ch := b.tick(); !ch.Empty() {
				t.Errorf("a tick later = %+v, want nothing", ch)
			}
		})
	}
}

func TestLinkForgetsTheSituation(t *testing.T) {
	for _, l := range []catalog.Link{catalog.LinkOffline, catalog.LinkStale} {
		b := newBoard(t)
		b.settle(frametest.Pilot())
		b.link(l)
		b.link(catalog.LinkConnected)
		b.frame(frametest.Pilot())
		b.wantText("status", "In game")
		b.wantSignals(map[string]bool{"pilot": false, "gear": true})
		b.wait(hold)
		b.tick()
		b.wantSignals(map[string]bool{"pilot": true})
	}
}

// After a still picture the same life and contract go on; after a lost
// connection nothing is sure any more.
func TestWhatALinkForgets(t *testing.T) {
	for _, tt := range []struct {
		link catalog.Link
		kept bool
	}{
		{catalog.LinkOffline, false},
		{catalog.LinkNoPassphrase, false},
		{catalog.LinkWrongPassphrase, false},
		{catalog.LinkStale, true},
		{catalog.LinkConnected, true},
	} {
		b := newBoard(t)
		b.frame(withEvents(withHealth(frametest.Pilot(), 5), downedEvent))
		b.link(tt.link)
		b.link(catalog.LinkConnected)
		f := withHealth(frametest.Pilot(), 5)
		f.Actor.State.TrackedContract.Details = nil
		f.Vehicle.State.Flight.Instruments.HydrogenFuel = 0
		b.frame(f)
		b.wantSignals(map[string]bool{"downed": tt.kept, "low_fuel": tt.kept})
		objective, fuel := "", ""
		if tt.kept {
			objective, fuel = "Deliver 3/5 boxes", "0%"
		}
		b.wantText("objective", objective)
		b.wantText("fuel", fuel)
	}
}

func TestObjective(t *testing.T) {
	details := func(text string) *pb.ContractDetails {
		return &pb.ContractDetails{CurrentObjective: &pb.ContractObjective{Text: text}}
	}
	show := func(c *pb.ActorContract) *pb.TelemetryStreamResponse {
		f := frametest.OnFoot()
		f.Actor.State.TrackedContract = c
		return f
	}
	noPlayer := frametest.OnFoot()
	noPlayer.Actor = nil

	type step struct {
		f    *pb.TelemetryStreamResponse
		want string
	}
	first := step{show(&pb.ActorContract{Revision: 1, Details: details("First")}), "First"}
	again := show(&pb.ActorContract{Revision: 1})
	next := show(&pb.ActorContract{Revision: 2})
	replaced := step{show(&pb.ActorContract{Revision: 2, Details: details("Second")}), "Second"}
	untracked := step{show(nil), ""}
	for name, steps := range map[string][]step{
		"kept":                               {first, {again, "First"}},
		"new revision, no details":           {first, {next, "First"}, {next, "First"}},
		"new revision, details later":        {first, {next, "First"}, replaced, {next, "Second"}},
		"replaced":                           {first, replaced},
		"no active objective":                {first, {show(&pb.ActorContract{Revision: 2, Details: &pb.ContractDetails{}}), ""}},
		"never any details":                  {{again, ""}, {next, ""}},
		"untracked, same revision":           {first, untracked, untracked, {again, "First"}, {again, "First"}},
		"untracked, other revision":          {first, untracked, {next, ""}, {next, ""}, replaced},
		"untracked, other, then the old one": {first, untracked, {next, ""}, untracked, {again, ""}},
		"untracked, new details":             {first, untracked, replaced},
		"text of an older revision":          {first, {next, "First"}, untracked, {next, ""}},
		"revision 0, same revision":          {first, {show(&pb.ActorContract{}), ""}, {again, "First"}},
		"revision 0, other revision":         {first, {show(&pb.ActorContract{}), ""}, {next, ""}},
		"revision 0 with details":            {{show(&pb.ActorContract{Details: details("First")}), ""}, {again, ""}},
		"loading screen, same revision":      {first, {frametest.Loading(), ""}, {again, "First"}},
		"loading screen, other revision":     {first, {frametest.Loading(), ""}, {next, ""}},
		"no player, same revision":           {first, {noPlayer, ""}, {again, "First"}},
		"no player, other revision":          {first, {noPlayer, ""}, {next, ""}},
		"main menu, same revision":           {first, {frametest.Menu(), ""}, {again, ""}},
		"main menu, other revision":          {first, {frametest.Menu(), ""}, {next, ""}},
	} {
		t.Run(name, func(t *testing.T) {
			b := newBoard(t)
			for i, s := range steps {
				b.frame(s.f)
				if got := b.values["objective"].Text; got != s.want {
					t.Errorf("step %d: objective = %q, want %q", i+1, got, s.want)
				}
			}
		})
	}
}

func TestDetailsSentWhileLoadingAreKept(t *testing.T) {
	b := newBoard(t)
	f := frametest.OnFoot()
	f.Game.State = pb.GameState_GAME_STATE_LOADING
	b.frame(f)
	b.wantText("objective", "")
	f = frametest.OnFoot()
	f.Actor.State.TrackedContract.Details = nil
	b.frame(f)
	b.wantText("objective", "Deliver 3/5 boxes")
}

func TestFuel(t *testing.T) {
	ship := func(class string, fuel float32) *pb.TelemetryStreamResponse {
		f := frametest.Pilot()
		f.Vehicle.State.ClassName = class
		f.Vehicle.State.Flight.Instruments.HydrogenFuel = fuel
		return f
	}
	b := newBoard(t)
	for i, s := range []struct {
		f    *pb.TelemetryStreamResponse
		text string
		low  bool
	}{
		{ship("A", 0), "", false},
		{ship("A", 0.5), "50%", false},
		{ship("A", 0.2), "20%", false},
		{ship("A", 0.19), "19%", true},
		{ship("A", 0), "0%", true},
		{ship("A", float32(math.NaN())), "", false},
		{ship("A", float32(math.Inf(-1))), "", false},
		{ship("A", -1), "0%", true},
		{frametest.OnFoot(), "", false},
		{ship("A", 0), "", false},
		{ship("A", 0.5), "50%", false},
		{ship("A", 0), "0%", true},
		{frametest.Loading(), "", false},
		{ship("A", 0), "", false},
		{ship("A", 0.5), "50%", false},
		{frametest.Menu(), "", false},
		{ship("A", 0), "", false},
		{ship("A", 0.5), "50%", false},
		{ship("B", 0), "", false},
		{ship("B", 0.1), "10%", true},
		{ship("A", 0), "", false},
	} {
		b.frame(s.f)
		if got := b.values["fuel"].Text; got != s.text || b.signals["low_fuel"] != s.low {
			t.Errorf("step %d: fuel = %q, low = %v, want %q, %v", i+1, got, b.signals["low_fuel"], s.text, s.low)
		}
	}
}

// fields calls do for every field of f and of the messages in it, but not of
// messages in lists. The path is the names from the top, as in
// "actor.state.location".
func fields(f *pb.TelemetryStreamResponse, do func(path string, in protoreflect.Message, field protoreflect.FieldDescriptor)) {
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

// at gives the field at path in f, and the message it is in.
func at(f *pb.TelemetryStreamResponse, path string) (protoreflect.Message, protoreflect.FieldDescriptor) {
	m := f.ProtoReflect()
	names := strings.Split(path, ".")
	for _, name := range names[:len(names)-1] {
		m = m.Get(m.Descriptor().Fields().ByName(protoreflect.Name(name))).Message()
	}
	return m, m.Descriptor().Fields().ByName(protoreflect.Name(names[len(names)-1]))
}

// The rows of the catalog by where they come from: s: is a signal, v: a value.
const (
	flightStateRows  = "s:gear s:landed s:vtol "
	settingsRows     = "s:decoupled s:cruise "
	instrumentRows   = "s:low_fuel v:fuel v:quantum_fuel v:speed v:altitude "
	annunciatorRows  = "s:missile_warning s:warning s:caution "
	quantumRows      = "s:quantum v:quantum_eta "
	flightRows       = flightStateRows + settingsRows + instrumentRows
	shipRows         = flightRows + annunciatorRows + quantumRows + "s:shields s:power s:engines s:weapons_power s:lights s:scm s:doors_locked v:ship v:shields v:hull "
	situationRows    = "s:pilot v:situation "
	vitalsRows       = "s:low_oxygen v:health v:oxygen v:hunger v:thirst v:body_temp "
	actorStateRows   = situationRows + "s:armistice s:crimestat v:location v:objective v:credits v:crimestat "
	everythingInPlay = "s:in_game " + shipRows + vitalsRows + actorStateRows
)

// wantOnlyGone checks that these rows went from on or filled to off or empty
// between before and after, and that all others stayed as they were.
func wantOnlyGone(t *testing.T, before, after *board, rows string) {
	t.Helper()
	gone := map[string]bool{}
	for _, row := range strings.Fields(rows) {
		gone[row] = true
	}
	for id, on := range after.signals {
		if gone["s:"+id] {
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
		if gone["v:"+id] {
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
		"vehicle.state.doors":                                    "s:doors_locked",
		"vehicle.state.annunciators":                             annunciatorRows,
		"vehicle.state.flight":                                   flightRows,
		"vehicle.state.flight.state":                             flightStateRows,
		"vehicle.state.flight.settings":                          settingsRows,
		"vehicle.state.flight.settings.ifcs_coupled":             "s:decoupled",
		"vehicle.state.flight.settings.ifcs_cruise_mode":         "s:cruise",
		"vehicle.state.flight.instruments":                       instrumentRows,
		"vehicle.state.power":                                    "s:shields s:power s:engines s:weapons_power",
		"vehicle.state.shields":                                  "v:shields",
		"vehicle.state.master_mode":                              "s:scm",
		"vehicle.state.quantum_travel":                           quantumRows,
		"actor":                                                  everythingInPlay,
		"actor.vitals":                                           vitalsRows,
		"actor.vitals.health":                                    "v:health",
		"actor.vitals.oxygen":                                    "s:low_oxygen v:oxygen",
		"actor.vitals.hunger":                                    "v:hunger",
		"actor.vitals.thirst":                                    "v:thirst",
		"actor.vitals.body_temperature":                          "v:body_temp",
		"actor.state":                                            shipRows + actorStateRows,
		"actor.state.location":                                   "s:armistice v:location",
		"actor.state.location.hierarchy":                         "v:location",
		"actor.state.tracked_contract":                           "v:objective",
		"actor.state.tracked_contract.details":                   "v:objective",
		"actor.state.tracked_contract.details.current_objective": "v:objective",
		"game": everythingInPlay,
	}
	var paths []string
	fields(busy(), func(path string, in protoreflect.Message, field protoreflect.FieldDescriptor) {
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
			in, field := at(f, path)
			in.Clear(field)
			b := newBoard(t)
			b.settle(f)
			if path == "game" {
				b.wantText("status", "Connected")
				b.values["status"] = full.values["status"]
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
	wantOnlyGone(t, full, b, "v:hull v:quantum_fuel v:quantum_eta")
}

func TestUnknownEnumNumbers(t *testing.T) {
	full := newBoard(t)
	full.settle(busy())
	want := map[string]string{
		"vehicle.state.doors.lock_state":     "s:doors_locked",
		"vehicle.state.annunciators.pwr":     "s:caution",
		"vehicle.state.annunciators.misl":    "s:missile_warning s:warning",
		"vehicle.state.flight.state.gear":    "s:gear",
		"vehicle.state.flight.state.vtol":    "s:vtol",
		"vehicle.state.master_mode.mode":     "s:scm",
		"vehicle.state.quantum_travel.state": quantumRows,
		"actor.state.locomotion":             situationRows + shipRows,
		"actor.state.crew_role":              situationRows,
		"game.state":                         everythingInPlay,
	}
	tested := 0
	fields(busy(), func(path string, _ protoreflect.Message, field protoreflect.FieldDescriptor) {
		if field.Kind() != protoreflect.EnumKind {
			return
		}
		tested++
		t.Run(path, func(t *testing.T) {
			f := busy()
			in, field := at(f, path)
			in.Set(field, protoreflect.ValueOfEnum(99))
			b := newBoard(t)
			b.settle(f)
			if path == "game.state" {
				b.wantText("status", "Connected")
				b.values["status"] = full.values["status"]
			}
			wantOnlyGone(t, full, b, want[path])
		})
	})
	if tested < len(want) {
		t.Errorf("only %d enum fields", tested)
	}
}

// What each value may look like, whatever the numbers in a frame are.
var plausible = map[string]*regexp.Regexp{
	"shields":      percentage,
	"hull":         percentage,
	"fuel":         percentage,
	"quantum_fuel": percentage,
	"quantum_eta":  regexp.MustCompile(`^(\d\d?:[0-5]\d)?$`),
	"speed":        regexp.MustCompile(`^(\d{1,4} m/s|\d{1,3}(,\d{3})? km/s)?$`),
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

func TestBadNumbers(t *testing.T) {
	// The rows that show a number.
	rows := map[string]string{
		"vehicle.state.health":                            "v:hull",
		"vehicle.state.shields.level":                     "v:shields",
		"vehicle.state.flight.instruments.speed":          "v:speed",
		"vehicle.state.flight.instruments.hydrogen_fuel":  "v:fuel s:low_fuel",
		"vehicle.state.flight.instruments.quantum_fuel":   "v:quantum_fuel",
		"vehicle.state.flight.instruments.radar_altitude": "v:altitude",
		"vehicle.state.quantum_travel.eta_seconds":        "v:quantum_eta",
		"actor.vitals.health.current":                     "v:health",
		"actor.vitals.health.max":                         "v:health",
		"actor.vitals.oxygen.current":                     "v:oxygen s:low_oxygen",
		"actor.vitals.oxygen.max":                         "v:oxygen s:low_oxygen",
		"actor.vitals.hunger.current":                     "v:hunger",
		"actor.vitals.hunger.max":                         "v:hunger",
		"actor.vitals.thirst.current":                     "v:thirst",
		"actor.vitals.thirst.max":                         "v:thirst",
		"actor.vitals.body_temperature.current":           "v:body_temp",
		"actor.vitals.body_temperature.max":               "v:body_temp",
	}
	full := newBoard(t)
	full.settle(busy())
	full.wantPlausible()
	set := func(path string, number float64) *board {
		f := busy()
		in, field := at(f, path)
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
	fields(busy(), func(path string, _ protoreflect.Message, field protoreflect.FieldDescriptor) {
		if field.IsList() || field.Kind() != protoreflect.FloatKind && field.Kind() != protoreflect.DoubleKind {
			return
		}
		if rows[path] != "" {
			tested++
		}
		for _, number := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
			t.Run(fmt.Sprint(path, " ", number), func(t *testing.T) {
				wantOnlyGone(t, full, set(path, number), rows[path])
			})
		}
		for _, number := range []float64{-1, 3.4e38} {
			set(path, number)
		}
		if strings.HasSuffix(path, ".max") {
			for _, number := range []float64{0, -1} {
				t.Run(fmt.Sprint(path, " ", number), func(t *testing.T) {
					wantOnlyGone(t, full, set(path, number), rows[path])
				})
			}
		}
	})
	if tested != len(rows) {
		t.Errorf("%d of %d fields tested", tested, len(rows))
	}

	for _, number := range []int64{math.MinInt64, -1, math.MaxInt64} {
		f := busy()
		f.Actor.State.UecBalance = number
		b := newBoard(t)
		b.settle(f)
		wantOnlyGone(t, full, b, "v:credits")
	}
	f := busy()
	f.Actor.State.CrimeStat = math.MaxUint32
	b := newBoard(t)
	b.settle(f)
	wantOnlyGone(t, full, b, "v:crimestat")
}

func FuzzFrame(f *testing.F) {
	noShip, unknown := busy(), busy()
	noShip.Vehicle = nil
	unknown.Actor.State.Locomotion = 99
	for _, seed := range []*pb.TelemetryStreamResponse{
		frametest.Menu(), frametest.Loading(), frametest.OnFoot(), frametest.Pilot(), busy(), noShip, unknown,
		seat(gunner, mining), withEvents(withHealth(frametest.OnFoot(), 0), downedEvent, deadEvent),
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
		// The board checks the ids and that at most one situation is on.
		b := newBoard(t)
		b.settle(&frame)
		b.wantPlausible()
		b.settle(frametest.Pilot())
		b.wantSignals(map[string]bool{"pilot": true})
		b.settle(&frame)
		b.wantPlausible()
		b.link(catalog.LinkOffline)
		b.wantOn()
		b.wantCleared()
	})
}

func BenchmarkUnchangedFrame(b *testing.B) {
	board := newBoard(b)
	f := busy()
	board.settle(f)
	b.ReportAllocs()
	for b.Loop() {
		if ch := board.c.Frame(f, board.now); !ch.Empty() {
			b.Fatal("the frame changed something")
		}
	}
}
