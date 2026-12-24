package catalog

import (
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/texts"
)

type view struct {
	texts       *texts.Texts
	status      texts.Word
	inPlay      bool
	situation   *situation
	header      *pb.FrameHeader
	game        *pb.GameFrame
	vitals      *pb.ActorVitals
	actor       *pb.ActorState
	environment *pb.ActorEnvironment
	ship        *pb.VehicleState
	weapons     *pb.WeaponsFrame
	turret      *pb.TurretFrame
	feedback    *pb.ForceFeedbackFrame
	kept        kept
}

func look(f *pb.TelemetryStreamResponse) view {
	v := view{status: statusOf(f), header: f.GetHeader(), game: f.GetGame()}
	if !isInGame(v.game) || f.GetActor() == nil {
		return v
	}
	v.inPlay = true
	v.vitals = f.GetActor().GetVitals()
	v.actor = f.GetActor().GetState()
	v.environment = f.GetActor().GetEnvironment()
	if isSeated(v.actor) {
		v.ship = f.GetVehicle().GetState()
		v.weapons = f.GetWeapons()
		v.turret = f.GetTurret()
		v.feedback = f.GetForceFeedback()
	}
	return v
}

func isInGame(g *pb.GameFrame) bool { return g.GetState() == pb.GameState_GAME_STATE_IN_GAME }

func statusOf(f *pb.TelemetryStreamResponse) texts.Word {
	switch f.GetGame().GetState() {
	case pb.GameState_GAME_STATE_FRONT_END:
		return texts.Menu
	case pb.GameState_GAME_STATE_LOADING:
		return texts.Loading
	case pb.GameState_GAME_STATE_IN_GAME:
		return texts.InGame
	}
	return LinkConnected.status()
}

func isSeated(a *pb.ActorState) bool {
	return a.GetLocomotion() == pb.ActorLocomotionState_ACTOR_LOCOMOTION_STATE_SEATED
}

type situation struct {
	id string
	is func(*pb.ActorState) bool
}

var situations = []situation{
	{"mining", inMode(pb.ActorOperatorMode_ACTOR_OPERATOR_MODE_MINING)},
	{"salvage", inMode(pb.ActorOperatorMode_ACTOR_OPERATOR_MODE_SALVAGE)},
	{"scanning", inMode(pb.ActorOperatorMode_ACTOR_OPERATOR_MODE_SCANNING)},
	{"gunner", inRole(pb.ActorCrewRole_ACTOR_CREW_ROLE_GUNNER)},
	{"pilot", inRole(pb.ActorCrewRole_ACTOR_CREW_ROLE_PILOT)},
	{"crew", inRole(pb.ActorCrewRole_ACTOR_CREW_ROLE_CREW)},
	{"on_foot", func(a *pb.ActorState) bool {
		l := a.GetLocomotion()
		return l == pb.ActorLocomotionState_ACTOR_LOCOMOTION_STATE_ON_FOOT ||
			l == pb.ActorLocomotionState_ACTOR_LOCOMOTION_STATE_EVA
	}},
}

func inMode(mode pb.ActorOperatorMode) func(*pb.ActorState) bool {
	return func(a *pb.ActorState) bool { return isSeated(a) && a.GetOperatorMode() == mode }
}

func inRole(role pb.ActorCrewRole) func(*pb.ActorState) bool {
	return func(a *pb.ActorState) bool { return isSeated(a) && a.GetCrewRole() == role }
}

func situationOf(a *pb.ActorState) *situation {
	for i := range situations {
		if situations[i].is(a) {
			return &situations[i]
		}
	}
	return nil
}

var signals = []struct {
	id string
	on func(*view) bool
}{
	{"in_game", func(v *view) bool { return v.inPlay }},
	{"gear", func(v *view) bool { return isOut(v.ship.GetFlight().GetState().GetGear()) }},
	{"shields", func(v *view) bool { return v.ship.GetPower().GetShieldGenerators() }},
	{"quantum", func(v *view) bool {
		s := v.ship.GetQuantumTravel().GetState()
		return s == pb.QuantumTravelState_QUANTUM_TRAVEL_STATE_ALIGNING ||
			s == pb.QuantumTravelState_QUANTUM_TRAVEL_STATE_TRAVELING
	}},
	{"quantum_ready", func(v *view) bool {
		return v.ship.GetQuantumTravel().GetState() == pb.QuantumTravelState_QUANTUM_TRAVEL_STATE_IDLE
	}},
	{"lights", func(v *view) bool { return v.ship.GetLightsEnabled() }},
	{"power", func(v *view) bool { return v.ship.GetPower().GetPowerplants() }},
	{"engines", func(v *view) bool { return v.ship.GetPower().GetEngines() }},
	{"weapons_power", func(v *view) bool { return v.ship.GetPower().GetWeapons() }},
	{"landed", func(v *view) bool { return v.ship.GetFlight().GetState().GetIsLanded() }},
	{"vtol", func(v *view) bool { return isOut(v.ship.GetFlight().GetState().GetVtol()) }},
	{"decoupled", func(v *view) bool {
		coupled := v.ship.GetFlight().GetSettings().GetIfcsCoupled()
		return coupled.GetEnabled() && !coupled.GetActive()
	}},
	{"cruise", func(v *view) bool {
		return v.ship.GetFlight().GetSettings().GetIfcsCruiseMode().GetActive()
	}},
	{"scm", func(v *view) bool {
		return v.ship.GetMasterMode().GetMode() == pb.VehicleMasterMode_VEHICLE_MASTER_MODE_SCM
	}},
	{"nav", func(v *view) bool {
		return v.ship.GetMasterMode().GetMode() == pb.VehicleMasterMode_VEHICLE_MASTER_MODE_NAVIGATION
	}},
	{"doors_locked", func(v *view) bool {
		return v.ship.GetDoors().GetLockState() == pb.VehicleDoorState_DOOR_LOCK_STATE_LOCKED
	}},
	{"missile_warning", func(v *view) bool {
		s := v.ship.GetAnnunciators().GetMisl()
		return isMinor(s) || isMajor(s)
	}},
	{"warning", func(v *view) bool { return anyLamp(v.ship.GetAnnunciators(), isMajor) }},
	{"caution", func(v *view) bool { return anyLamp(v.ship.GetAnnunciators(), isMinor) }},
	{"armistice", func(v *view) bool { return v.actor.GetLocation().GetArmisticeZone() }},
	{"crimestat", func(v *view) bool { return v.actor.GetCrimeStat() > 0 }},
	{"downed", func(v *view) bool { return v.kept.life.downed }},
	{"dead", func(v *view) bool { return v.kept.life.dead }},
	{"low_oxygen", func(v *view) bool { return part(v.vitals.GetOxygen()) < lowOxygenPart }},
	{"low_fuel", func(v *view) bool { return v.fuel() < lowFuelPart }},
}

const (
	lowOxygenPart = 0.3
	lowFuelPart   = 0.2
)

func isOut(s pb.VehicleComponentDeploymentState) bool {
	return s == pb.VehicleComponentDeploymentState_VEHICLE_COMPONENT_DEPLOYMENT_STATE_DEPLOYING ||
		s == pb.VehicleComponentDeploymentState_VEHICLE_COMPONENT_DEPLOYMENT_STATE_DEPLOYED
}

type lamp = pb.VehicleAnnunciator_AnnunciatorState

func isMinor(s lamp) bool {
	return s == pb.VehicleAnnunciator_ANNUNCIATOR_STATE_MINOR_FLASHING ||
		s == pb.VehicleAnnunciator_ANNUNCIATOR_STATE_MINOR_ON
}

func isMajor(s lamp) bool {
	return s == pb.VehicleAnnunciator_ANNUNCIATOR_STATE_MAJOR_FLASHING ||
		s == pb.VehicleAnnunciator_ANNUNCIATOR_STATE_MAJOR_ON
}

func anyLamp(a *pb.VehicleAnnunciator, is func(lamp) bool) bool {
	return is(a.GetPwr()) || is(a.GetWpn()) || is(a.GetThr()) || is(a.GetShld()) || is(a.GetCool()) ||
		is(a.GetQdrv()) || is(a.GetRadr()) || is(a.GetProx()) || is(a.GetHit()) || is(a.GetMisl())
}
