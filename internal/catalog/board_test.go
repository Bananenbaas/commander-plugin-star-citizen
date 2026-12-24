package catalog_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/Bananenbaas/commander-plugins/protocol"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/frametest"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/texts"
)

const hold = 500 * time.Millisecond

type board struct {
	t       testing.TB
	c       *catalog.Catalog
	now     time.Time
	values  map[string]protocol.Value
	signals map[string]bool
}

func newBoard(t testing.TB) *board {
	return &board{
		t: t, c: catalog.New(texts.English()), now: time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC),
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
	changed := slices.Concat(ch.Values, ch.SlowValues)
	for _, v := range changed {
		if old, known := b.values[v.ID]; known && old == v {
			b.t.Errorf("value %s sent again without a change", v.ID)
		}
		b.values[v.ID] = v
	}
	if first && (len(ch.Signals) != len(situations)+len(states) || len(changed) != len(values)) {
		b.t.Errorf("first change has %d signals and %d values", len(ch.Signals), len(changed))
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
	if ch.Empty() != (len(ch.Signals)+len(changed) == 0) {
		b.t.Error("Empty is wrong")
	}
	if b.values["status"] != status && !ch.Urgent {
		b.t.Error("a new status is not urgent")
	}
	on := []string{""}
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

func isShownWithoutAPlayer(id string) bool {
	return slices.Contains(strings.Fields(gameRows+"value:status value:server_time value:player_event"), "value:"+id)
}

func (b *board) wantClearedOutOfPlay() {
	b.t.Helper()
	for id, v := range b.values {
		if !isShownWithoutAPlayer(id) && v != (protocol.Value{ID: id}) {
			b.t.Errorf("value %s = %+v, want it empty", id, v)
		}
	}
}

func (b *board) wantCleared() {
	b.t.Helper()
	for id, v := range b.values {
		if id != "status" && v != (protocol.Value{ID: id}) {
			b.t.Errorf("value %s = %+v, want it empty", id, v)
		}
	}
}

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

func busy() *pb.TelemetryStreamResponse {
	f := frametest.Full()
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
