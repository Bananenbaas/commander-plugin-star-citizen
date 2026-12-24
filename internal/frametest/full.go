package frametest

import (
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
)

func Full() *pb.TelemetryStreamResponse {
	f := Pilot()
	now := time.Date(2026, 12, 24, 14, 5, 6, 0, time.UTC)
	f.Header.GameTimeUnixMs = now.UnixMilli()
	f.Game.Debug = &pb.GameDebugInfo{
		Fps: 72, FrameTimeMs: 13.9, MainThreadMs: 9, RenderThreadMs: 7.5, GpuMs: proto.Float32(12.1),
		Vram:               &pb.VideoMemory{UsedMb: 6554, BudgetMb: 8192},
		Network:            &pb.NetworkStats{PingMs: 38, PacketLossPercent: 0.4, BitsPerSecondIn: 1_300_000, BitsPerSecondOut: 48_000},
		Server:             &pb.ServerPerformance{Fps: 28, MinFrameTimeMs: 20, MaxFrameTimeMs: 90, HitchCount: 3},
		UniverseTimeUnixMs: time.Date(2956, 12, 24, 14, 5, 0, 0, time.UTC).UnixMilli(),
		ShardId:            proto.String("test-shard-1"),
		ShardName:          proto.String("EUW 001"),
	}
	f.Actor.Vitals = &pb.ActorVitals{
		Health: gauge(100, 100), Oxygen: gauge(98, 100), Hunger: gauge(73, 100), Thirst: gauge(40, 100),
		BodyTemperature: gauge(37, 100), HeartRate: 61, Gravity: 1, Pressure: 1,
	}
	f.Actor.Environment = &pb.ActorEnvironment{ExternalTemperature: 21, AmbientRadiationRate: 0.25, BreathableAtmosphere: true}
	player := f.Actor.State
	player.PlayerName = "StarPilot42"
	player.CrimeStat = 2
	player.Location = &pb.ActorLocation{
		Hierarchy: []*pb.LocationName{
			{Id: "system", DisplayName: "Stanton"}, {Id: "planet", DisplayName: "Hurston"}, {Id: "city", DisplayName: "Lorville"},
		},
		Jurisdiction: &pb.LocationName{Id: "law", DisplayName: "Hurston Dynamics"},
	}
	player.TrackedContract = &pb.ActorContract{Revision: 3, Details: &pb.ContractDetails{
		ContractId: "test-contract", Title: "Cargo Haul", GiverName: "Covalex",
		CurrentObjective:    &pb.ContractObjective{Text: "Deliver 3/5 boxes to Area18"},
		ObjectivesCompleted: 2, ObjectivesTotal: 5,
		EndsAtUnixMs: proto.Int64(now.Add(14*time.Minute + 32*time.Second).UnixMilli()),
	}}

	ship := f.Vehicle.State
	ship.Manufacturer = "Drake Interplanetary"
	ship.Health = proto.Float32(0.93)
	ship.Shields = &pb.VehicleShields{Level: 0.85, Faces: []float32{0.85, 0.85, 0.85, 0.85}}
	ship.Flight.State.Transformation = pb.VehicleComponentDeploymentState_VEHICLE_COMPONENT_DEPLOYMENT_STATE_RETRACTED.Enum()
	ship.Flight.Instruments = &pb.VehicleFlightInstruments{
		Speed: 163, HydrogenFuel: 0.72, QuantumFuel: proto.Float32(0.64), GMeter: gauge(1.2, 6.4),
		Boost:    &pb.VehicleThrusterBoost{Output: 0.6, Reserves: 0.85},
		Altitude: proto.Float32(12_400), RadarAltitude: 850, VerticalSpeedIndicator: 12, AtmosphericDensity: 1.2, Heading: 247,
	}
	settings := ship.Flight.Settings
	settings.IfcsProximityAssistLanding = &pb.Availability{Enabled: true}
	settings.IfcsWindCompensation = &pb.Availability{Enabled: true}
	settings.IfcsCommandBehaviour = &pb.Availability{Enabled: true}
	ship.QuantumTravel = &pb.VehicleQuantumTravel{
		State: pb.QuantumTravelState_QUANTUM_TRAVEL_STATE_TRAVELING, SpoolRatio: 0.8, CalibrationRatio: 0.6,
		Destination: &pb.LocationName{Id: "moon", DisplayName: "Daymar"},
		EtaSeconds:  proto.Float32(84), RemainingDistanceM: proto.Float64(12.35e9),
	}

	f.Weapons.PresetName = "All Weapons"
	f.Weapons.Weapons = nil
	for range 4 {
		f.Weapons.Weapons = append(f.Weapons.Weapons, readyWeapon())
	}
	f.Weapons.Countermeasures = []*pb.Countermeasures{
		{Type: pb.Countermeasures_COUNTERMEASURE_TYPE_DECOY, Amount: 24},
		{Type: pb.Countermeasures_COUNTERMEASURE_TYPE_NOISE, Amount: 5},
		{Type: pb.Countermeasures_COUNTERMEASURE_TYPE_DECOY, Amount: 24},
	}
	axes := func() *pb.FeedbackAxes {
		axis := func() *pb.AxisFeedback { return &pb.AxisFeedback{Resistance: 0.35, Damping: 0.35} }
		return &pb.FeedbackAxes{X: axis(), Y: axis(), Z: axis()}
	}
	f.ForceFeedback = &pb.ForceFeedbackFrame{Angular: axes(), Linear: axes(), Gunfire: 0.6, StickShaker: 0.4}
	f.Events = &pb.EventsFrame{Events: []*pb.GameEvent{{Type: pb.GameEvent_GAME_EVENT_TYPE_ACTOR_ENTER_SEAT}}}
	return f
}

func FullWithEightWeapons() *pb.TelemetryStreamResponse {
	f := Full()
	for len(f.Weapons.Weapons) < 8 {
		f.Weapons.Weapons = append(f.Weapons.Weapons, readyWeapon())
	}
	return f
}

func readyWeapon() *pb.WeaponState {
	return &pb.WeaponState{Name: "CF-227 Badger Laser Repeater", IsPowered: true, ReadyToFire: true, ContainedInPreset: true}
}

func EverythingChanging(step int) *pb.TelemetryStreamResponse {
	f := FullWithEightWeapons()
	changeEveryField(f.ProtoReflect(), step)
	f.Game.State = pb.GameState_GAME_STATE_IN_GAME
	f.Actor.State.Locomotion = pb.ActorLocomotionState_ACTOR_LOCOMOTION_STATE_SEATED
	f.Actor.State.TrackedContract.Revision = uint32(step + 1)
	f.Header.GameTimeUnixMs = Full().Header.GameTimeUnixMs + int64(step)*time.Minute.Milliseconds()
	f.Game.Debug.UniverseTimeUnixMs = Full().Game.Debug.UniverseTimeUnixMs + int64(step)*time.Minute.Milliseconds()
	return Seq(f, uint64(step+1))
}

func changeEveryField(m protoreflect.Message, step int) {
	fields := m.Descriptor().Fields()
	for i := range fields.Len() {
		field := fields.Get(i)
		switch {
		case field.IsList():
			changeEveryItem(field, m.Get(field).List(), step)
		case field.Message() == nil:
			m.Set(field, changed(field, m.Get(field), step))
		case m.Has(field):
			changeEveryField(m.Get(field).Message(), step)
		}
	}
}

func changeEveryItem(field protoreflect.FieldDescriptor, list protoreflect.List, step int) {
	for i := range list.Len() {
		if field.Message() != nil {
			changeEveryField(list.Get(i).Message(), step)
		} else {
			list.Set(i, changed(field, list.Get(i), step))
		}
	}
}

func changed(field protoreflect.FieldDescriptor, value protoreflect.Value, step int) protoreflect.Value {
	const steps = 6
	n := step % steps
	left := float64(steps-n) / steps
	switch field.Kind() {
	case protoreflect.BoolKind:
		return protoreflect.ValueOfBool(step%2 == 0)
	case protoreflect.EnumKind:
		numbers := field.Enum().Values()
		return protoreflect.ValueOfEnum(numbers.Get(1 + step%(numbers.Len()-1)).Number())
	case protoreflect.FloatKind:
		return protoreflect.ValueOfFloat32(float32(value.Float() * left))
	case protoreflect.DoubleKind:
		return protoreflect.ValueOfFloat64(value.Float() * left)
	case protoreflect.Uint32Kind:
		return protoreflect.ValueOfUint32(uint32(float64(value.Uint())*left) + uint32(n))
	case protoreflect.Int64Kind:
		return protoreflect.ValueOfInt64(value.Int() + int64(n))
	case protoreflect.StringKind:
		return protoreflect.ValueOfString(string(rune('A'+n)) + value.String())
	}
	return value
}
