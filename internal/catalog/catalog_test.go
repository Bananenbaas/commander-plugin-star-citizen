package catalog_test

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/Bananenbaas/commander-plugins/protocol"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/frametest"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
)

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
	{ID: "speed_or_eta", Name: "Speed or quantum ETA"},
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
		!slices.Equal(ch.Values, []protocol.Value{{ID: "speed", Text: "12 m/s"}, {ID: "speed_or_eta", Text: "12 m/s"}}) || ch.Urgent {
		t.Errorf("change = %+v, want lights and speed, not urgent", ch)
	}
}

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
		{ID: "speed_or_eta", Text: "0 m/s"},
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

func TestOutOfPlayIsEmpty(t *testing.T) {
	for _, state := range []pb.GameState{
		pb.GameState_GAME_STATE_LOADING, pb.GameState_GAME_STATE_FRONT_END, pb.GameState_GAME_STATE_UNSPECIFIED,
	} {
		t.Run(state.String(), func(t *testing.T) {
			b := newBoard(t)
			b.settle(busy())
			f := busy()
			f.Game.State = state
			b.frame(f)
			b.wantOn()
			b.wantCleared()
		})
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
	withLeftoverSeatFields := walking(onFoot)
	withLeftoverSeatFields.Actor.State.CrewRole = pilot
	withLeftoverSeatFields.Actor.State.OperatorMode = mining.Enum()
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
		{"on foot with seat fields", withLeftoverSeatFields, "on_foot"},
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
	for _, id := range []string{"ship", "shields", "hull", "fuel", "quantum_fuel", "quantum_eta", "speed", "speed_or_eta", "altitude"} {
		b.wantValue(id, "", "")
	}
}

func TestStateSignals(t *testing.T) {
	for _, tt := range []struct {
		name string
		id   string
		set  func(ship *pb.VehicleState, actor *pb.ActorState)
	}{
		{"shields", "shields", func(s *pb.VehicleState, _ *pb.ActorState) { s.Power.ShieldGenerators = true }},
		{"power", "power", func(s *pb.VehicleState, _ *pb.ActorState) { s.Power.Powerplants = true }},
		{"engines", "engines", func(s *pb.VehicleState, _ *pb.ActorState) { s.Power.Engines = true }},
		{"weapons power", "weapons_power", func(s *pb.VehicleState, _ *pb.ActorState) { s.Power.Weapons = true }},
		{"other power", "", func(s *pb.VehicleState, _ *pb.ActorState) {
			s.Power.Coolers, s.Power.LifeSupport, s.Power.GravityGenerators = true, true, true
			s.Power.Sensors, s.Power.ShieldEmitters = true, true
		}},
		{"lights", "lights", func(s *pb.VehicleState, _ *pb.ActorState) { s.LightsEnabled = true }},
		{"landed", "landed", func(s *pb.VehicleState, _ *pb.ActorState) { s.Flight.State.IsLanded = true }},
		{"decoupled", "decoupled", func(s *pb.VehicleState, _ *pb.ActorState) {
			s.Flight.Settings.IfcsCoupled = &pb.Availability{Enabled: true}
		}},
		{"coupled", "", func(s *pb.VehicleState, _ *pb.ActorState) {
			s.Flight.Settings.IfcsCoupled = &pb.Availability{Enabled: true, Active: true}
		}},
		{"coupling not available", "", func(s *pb.VehicleState, _ *pb.ActorState) { s.Flight.Settings.IfcsCoupled = &pb.Availability{} }},
		{"cruise", "cruise", func(s *pb.VehicleState, _ *pb.ActorState) {
			s.Flight.Settings.IfcsCruiseMode = &pb.Availability{Enabled: true, Active: true}
		}},
		{"cruise off", "", func(s *pb.VehicleState, _ *pb.ActorState) {
			s.Flight.Settings.IfcsCruiseMode = &pb.Availability{Enabled: true}
		}},
		{"SCM", "scm", func(s *pb.VehicleState, _ *pb.ActorState) {
			s.MasterMode.Mode = pb.VehicleMasterMode_VEHICLE_MASTER_MODE_SCM
		}},
		{"NAV", "nav", func(s *pb.VehicleState, _ *pb.ActorState) {
			s.MasterMode.Mode = pb.VehicleMasterMode_VEHICLE_MASTER_MODE_NAVIGATION
		}},
		{"stealth", "", func(s *pb.VehicleState, _ *pb.ActorState) {
			s.MasterMode.Mode = pb.VehicleMasterMode_VEHICLE_MASTER_MODE_STEALTH
		}},
		{"doors locked", "doors_locked", func(s *pb.VehicleState, _ *pb.ActorState) {
			s.Doors.LockState = pb.VehicleDoorState_DOOR_LOCK_STATE_LOCKED
		}},
		{"doors closed but unlocked", "", func(s *pb.VehicleState, _ *pb.ActorState) {
			s.Doors.LockState = pb.VehicleDoorState_DOOR_LOCK_STATE_UNLOCKED
			s.Doors.OpenState = pb.VehicleDoorState_DOOR_OPEN_STATE_CLOSED
		}},
		{"armistice", "armistice", func(_ *pb.VehicleState, a *pb.ActorState) { a.Location.ArmisticeZone = true }},
		{"crimestat", "crimestat", func(_ *pb.VehicleState, a *pb.ActorState) { a.CrimeStat = 1 }},
	} {
		t.Run(tt.name, func(t *testing.T) {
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
		})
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
		t.Run(state.String(), func(t *testing.T) {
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
		})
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
		t.Run(state.String(), func(t *testing.T) {
			f := frametest.Pilot()
			f.Vehicle.State.QuantumTravel = &pb.VehicleQuantumTravel{State: state, EtaSeconds: proto.Float32(75)}
			b := newBoard(t)
			b.frame(f)
			b.wantSignals(map[string]bool{"quantum": want.busy, "quantum_ready": want.ready})
			b.wantText("quantum_eta", want.eta)
		})
	}
}

func TestSpeedOrETA(t *testing.T) {
	const (
		idle      = pb.QuantumTravelState_QUANTUM_TRAVEL_STATE_IDLE
		aligning  = pb.QuantumTravelState_QUANTUM_TRAVEL_STATE_ALIGNING
		traveling = pb.QuantumTravelState_QUANTUM_TRAVEL_STATE_TRAVELING
	)
	flying := func(state pb.QuantumTravelState, eta *float32) *pb.TelemetryStreamResponse {
		f := frametest.Pilot()
		f.Vehicle.State.Flight.Instruments.Speed = 455
		f.Vehicle.State.QuantumTravel = &pb.VehicleQuantumTravel{State: state, EtaSeconds: eta}
		return f
	}
	noQuantum := flying(idle, nil)
	noQuantum.Vehicle.State.QuantumTravel = nil
	for _, tt := range []struct {
		name  string
		frame *pb.TelemetryStreamResponse
		want  string
	}{
		{"traveling with an ETA", flying(traveling, proto.Float32(48)), "QT 0:48"},
		{"traveling without an ETA", flying(traveling, nil), "455 m/s"},
		{"traveling with an impossible ETA", flying(traveling, proto.Float32(-1)), "455 m/s"},
		{"aligning", flying(aligning, proto.Float32(48)), "455 m/s"},
		{"idle", flying(idle, proto.Float32(48)), "455 m/s"},
		{"no quantum section", noQuantum, "455 m/s"},
		{"on foot", frametest.OnFoot(), ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			b := newBoard(t)
			b.frame(tt.frame)
			b.wantValue("speed_or_eta", tt.want, "")
		})
	}
	t.Run("into and out of quantum travel", func(t *testing.T) {
		b := newBoard(t)
		for _, step := range []struct {
			state pb.QuantumTravelState
			want  string
		}{{idle, "455 m/s"}, {traveling, "QT 0:48"}, {idle, "455 m/s"}} {
			b.frame(flying(step.state, proto.Float32(48)))
			b.wantText("speed_or_eta", step.want)
			b.wait(50 * time.Millisecond)
		}
	})
}

func TestShieldsValueInNAVMode(t *testing.T) {
	const (
		nav     = pb.VehicleMasterMode_VEHICLE_MASTER_MODE_NAVIGATION
		scm     = pb.VehicleMasterMode_VEHICLE_MASTER_MODE_SCM
		stealth = pb.VehicleMasterMode_VEHICLE_MASTER_MODE_STEALTH
		gray    = "#8A93A0"
	)
	flying := func(mode pb.VehicleMasterMode, level float32) *pb.TelemetryStreamResponse {
		f := frametest.Pilot()
		f.Vehicle.State.MasterMode.Mode = mode
		f.Vehicle.State.Shields.Level = level
		return f
	}
	noShields := flying(nav, 0)
	noShields.Vehicle.State.Shields = nil
	noMode := flying(nav, 0)
	noMode.Vehicle.State.MasterMode = nil
	for _, tt := range []struct {
		name        string
		frame       *pb.TelemetryStreamResponse
		text, color string
	}{
		{"NAV with shields down", flying(nav, 0), "off", gray},
		{"NAV with full shields", flying(nav, 1), "off", gray},
		{"NAV without a shields section", noShields, "", ""},
		{"SCM with shields down", flying(scm, 0), "0%", red},
		{"stealth with shields down", flying(stealth, 0), "0%", red},
		{"no master mode", noMode, "0%", red},
	} {
		t.Run(tt.name, func(t *testing.T) {
			b := newBoard(t)
			b.frame(tt.frame)
			b.wantValue("shields", tt.text, tt.color)
		})
	}
	t.Run("into NAV mode and back", func(t *testing.T) {
		b := newBoard(t)
		for _, step := range []struct {
			mode        pb.VehicleMasterMode
			text, color string
		}{{scm, "100%", green}, {nav, "off", gray}, {scm, "100%", green}} {
			b.frame(flying(step.mode, 1))
			b.wantValue("shields", step.text, step.color)
			b.wait(50 * time.Millisecond)
		}
	})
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
			t.Run(fmt.Sprint(panel.Get(i).Name(), " ", state), func(t *testing.T) {
				f := frametest.Pilot()
				f.Vehicle.State.Annunciators.ProtoReflect().Set(panel.Get(i), protoreflect.ValueOfEnum(state.Number()))
				b := newBoard(t)
				b.frame(f)
				b.wantSignals(map[string]bool{
					"caution":         want.minor,
					"warning":         want.major,
					"missile_warning": panel.Get(i).Name() == "misl" && (want.minor || want.major),
				})
			})
		}
	}
}

func TestLowOxygen(t *testing.T) {
	for _, tt := range []struct {
		name   string
		oxygen *pb.Gauge
		on     bool
	}{
		{"98 of 100", &pb.Gauge{Current: 98, Max: 100}, false},
		{"30 of 100", &pb.Gauge{Current: 30, Max: 100}, false},
		{"29.9 of 100", &pb.Gauge{Current: 29.9, Max: 100}, true},
		{"0 of 100", &pb.Gauge{Current: 0, Max: 100}, true},
		{"15 of 50", &pb.Gauge{Current: 15, Max: 50}, false},
		{"14 of 50", &pb.Gauge{Current: 14, Max: 50}, true},
		{"0 of 0", &pb.Gauge{Current: 0, Max: 0}, false},
		{"no gauge", nil, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := frametest.OnFoot()
			f.Actor.Vitals.Oxygen = tt.oxygen
			b := newBoard(t)
			b.frame(f)
			b.wantSignals(map[string]bool{"low_oxygen": tt.on})
		})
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
	for name, l := range map[string]catalog.Link{"offline": catalog.LinkOffline, "stale": catalog.LinkStale} {
		t.Run(name, func(t *testing.T) {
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
		})
	}
}

func TestWhatALinkForgets(t *testing.T) {
	for _, tt := range []struct {
		name string
		link catalog.Link
		kept bool
	}{
		{"offline", catalog.LinkOffline, false},
		{"no passphrase", catalog.LinkNoPassphrase, false},
		{"wrong passphrase", catalog.LinkWrongPassphrase, false},
		{"stale", catalog.LinkStale, true},
		{"connected", catalog.LinkConnected, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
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
		})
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
		"untracked, back, new revision":      {first, untracked, {again, "First"}, {next, "First"}},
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
		{ship("", 0.5), "50%", false},
		{frametest.OnFoot(), "", false},
		{ship("", 0), "", false},
	} {
		b.frame(s.f)
		if got := b.values["fuel"].Text; got != s.text || b.signals["low_fuel"] != s.low {
			t.Errorf("step %d: fuel = %q, low = %v, want %q, %v", i+1, got, b.signals["low_fuel"], s.text, s.low)
		}
	}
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
