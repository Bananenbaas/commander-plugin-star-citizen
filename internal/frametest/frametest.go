// Package frametest makes telemetry frames for tests. Everything in them is
// made up. Each call gives a new frame, so a test can change it freely.
package frametest

import (
	"google.golang.org/protobuf/proto"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
)

// Menu is the main menu: no player, no ship.
func Menu() *pb.TelemetryStreamResponse {
	return frame(pb.GameState_GAME_STATE_FRONT_END)
}

// Loading is a loading screen.
func Loading() *pb.TelemetryStreamResponse {
	return frame(pb.GameState_GAME_STATE_LOADING)
}

// OnFoot is a healthy player who walks through a city and tracks a contract.
func OnFoot() *pb.TelemetryStreamResponse {
	f := frame(pb.GameState_GAME_STATE_IN_GAME)
	f.Game.GameMode = "SC_Default"
	f.Actor = &pb.ActorFrame{
		Vitals: &pb.ActorVitals{
			Health:          gauge(100, 100),
			Oxygen:          gauge(98, 100),
			Hunger:          gauge(64, 100),
			Thirst:          gauge(57, 100),
			BodyTemperature: gauge(37, 100),
			HeartRate:       72,
			Gravity:         1,
			Pressure:        1,
		},
		State: &pb.ActorState{
			Locomotion: pb.ActorLocomotionState_ACTOR_LOCOMOTION_STATE_ON_FOOT,
			UecBalance: 1234567,
			Location: &pb.ActorLocation{
				Hierarchy: []*pb.LocationName{
					{Id: "system", DisplayName: "Test System"},
					{Id: "planet", DisplayName: "Test Planet"},
					{Id: "city", DisplayName: "Test City"},
				},
				Jurisdiction: &pb.LocationName{Id: "law", DisplayName: "Test Law"},
			},
			TrackedContract: &pb.ActorContract{
				Revision: 3,
				Details: &pb.ContractDetails{
					ContractId:       "test-contract",
					Title:            "Test delivery",
					GiverName:        "Test Giver",
					CurrentObjective: &pb.ContractObjective{Text: "Deliver 3/5 boxes"},
					ObjectivesTotal:  2,
				},
			},
		},
		Environment: &pb.ActorEnvironment{ExternalTemperature: 21, BreathableAtmosphere: true},
	}
	return f
}

// Pilot is a player in the pilot's seat of a healthy, landed ship: power,
// engines and shields on, gear down, weapons and lights off.
func Pilot() *pb.TelemetryStreamResponse {
	f := OnFoot()
	f.Actor.State.Locomotion = pb.ActorLocomotionState_ACTOR_LOCOMOTION_STATE_SEATED
	f.Actor.State.CrewRole = pb.ActorCrewRole_ACTOR_CREW_ROLE_PILOT
	f.Actor.State.SeatName = "Pilot Seat"
	f.Actor.State.OperatorMode = pb.ActorOperatorMode_ACTOR_OPERATOR_MODE_FLIGHT.Enum()

	const (
		nominal   = pb.VehicleAnnunciator_ANNUNCIATOR_STATE_NOMINAL
		retracted = pb.VehicleComponentDeploymentState_VEHICLE_COMPONENT_DEPLOYMENT_STATE_RETRACTED
		deployed  = pb.VehicleComponentDeploymentState_VEHICLE_COMPONENT_DEPLOYMENT_STATE_DEPLOYED
	)
	on := func() *pb.Availability { return &pb.Availability{Enabled: true, Active: true} }
	off := func() *pb.Availability { return &pb.Availability{Enabled: true} }
	f.Vehicle = &pb.VehicleFrame{State: &pb.VehicleState{
		Name:         "Prospector",
		ClassName:    "MISC_Prospector",
		Manufacturer: "Test Maker",
		Type:         pb.VehicleType_VEHICLE_TYPE_SPACESHIP,
		Doors: &pb.VehicleDoorState{
			OpenState: pb.VehicleDoorState_DOOR_OPEN_STATE_CLOSED,
			LockState: pb.VehicleDoorState_DOOR_LOCK_STATE_UNLOCKED,
		},
		Annunciators: &pb.VehicleAnnunciator{
			Pwr: nominal, Wpn: nominal, Thr: nominal, Shld: nominal, Cool: nominal,
			Qdrv: nominal, Radr: nominal, Prox: nominal, Hit: nominal, Misl: nominal,
		},
		Flight: &pb.VehicleFlight{
			State: &pb.VehicleFlightState{
				IsLanded: true,
				Gear:     deployed.Enum(),
				Vtol:     retracted.Enum(),
			},
			Settings: &pb.VehicleFlightSettings{
				IfcsCoupled:             on(),
				IfcsEsp:                 on(),
				IfcsGravityCompensation: on(),
				IfcsGSafe:               on(),
				IfcsCruiseMode:          off(),
				IfcsSpeedLimiter:        off(),
				IfcsProximityAssist:     off(),
				IfcsStability:           on(),
				IfcsCore:                on(),
			},
			Instruments: &pb.VehicleFlightInstruments{
				HydrogenFuel:       0.74,
				QuantumFuel:        proto.Float32(0.61),
				GMeter:             gauge(1, 3),
				Boost:              &pb.VehicleThrusterBoost{Reserves: 1},
				Altitude:           proto.Float32(120),
				RadarAltitude:      4,
				AtmosphericDensity: 1.2,
				Heading:            270,
			},
		},
		Power: &pb.VehiclePowerState{
			Powerplants: true, Engines: true, Coolers: true, LifeSupport: true,
			GravityGenerators: true, Sensors: true, ShieldGenerators: true, ShieldEmitters: true,
		},
		Shields: &pb.VehicleShields{Level: 0.82, Faces: []float32{0.82}},
		Health:  proto.Float32(0.97),
		MasterMode: &pb.VehicleMasterModeState{
			Mode: pb.VehicleMasterMode_VEHICLE_MASTER_MODE_SCM, Spooled: true,
		},
		QuantumTravel: &pb.VehicleQuantumTravel{
			State: pb.QuantumTravelState_QUANTUM_TRAVEL_STATE_IDLE,
		},
	}}
	f.Weapons = &pb.WeaponsFrame{
		Settings:        &pb.WeaponsSettings{PrecisionLines: true},
		PresetName:      "Test Weapons",
		Weapons:         []*pb.WeaponState{{Name: "Test Laser"}},
		Countermeasures: []*pb.Countermeasures{{Amount: 24}},
	}
	return f
}

// Seq gives f the sequence number n, and returns f.
func Seq(f *pb.TelemetryStreamResponse, n uint64) *pb.TelemetryStreamResponse {
	if f.Header == nil {
		f.Header = &pb.FrameHeader{}
	}
	f.Header.Sequence = n
	return f
}

func frame(state pb.GameState) *pb.TelemetryStreamResponse {
	return &pb.TelemetryStreamResponse{
		Header: &pb.FrameHeader{Sequence: 1},
		Game:   &pb.GameFrame{State: state},
	}
}

func gauge(current, max float32) *pb.Gauge { return &pb.Gauge{Current: current, Max: max} }
