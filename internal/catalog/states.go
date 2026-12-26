package catalog

import (
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/texts"
)

var deploymentWords = map[pb.VehicleComponentDeploymentState]texts.Word{
	pb.VehicleComponentDeploymentState_VEHICLE_COMPONENT_DEPLOYMENT_STATE_RETRACTED:  texts.Retracted,
	pb.VehicleComponentDeploymentState_VEHICLE_COMPONENT_DEPLOYMENT_STATE_DEPLOYING:  texts.Deploying,
	pb.VehicleComponentDeploymentState_VEHICLE_COMPONENT_DEPLOYMENT_STATE_DEPLOYED:   texts.Deployed,
	pb.VehicleComponentDeploymentState_VEHICLE_COMPONENT_DEPLOYMENT_STATE_RETRACTING: texts.Retracting,
}

var doorWords = map[pb.VehicleDoorState_DoorOpenState]texts.Word{
	pb.VehicleDoorState_DOOR_OPEN_STATE_OPENED: texts.DoorsOpen,
	pb.VehicleDoorState_DOOR_OPEN_STATE_CLOSED: texts.DoorsClosed,
}

var doorLockWords = map[pb.VehicleDoorState_DoorLockState]texts.Word{
	pb.VehicleDoorState_DOOR_LOCK_STATE_UNLOCKED: texts.DoorLocksUnlocked,
	pb.VehicleDoorState_DOOR_LOCK_STATE_LOCKED:   texts.DoorLocksLocked,
}

var vehicleTypeWords = map[pb.VehicleType]texts.Word{
	pb.VehicleType_VEHICLE_TYPE_SPACESHIP: texts.Spaceship,
	pb.VehicleType_VEHICLE_TYPE_GROUND:    texts.Ground,
	pb.VehicleType_VEHICLE_TYPE_GRAVLEV:   texts.Gravlev,
	pb.VehicleType_VEHICLE_TYPE_BOAT:      texts.Boat,
}

var masterModeWords = map[pb.VehicleMasterMode]texts.Word{
	pb.VehicleMasterMode_VEHICLE_MASTER_MODE_NAVIGATION: texts.NAV,
	pb.VehicleMasterMode_VEHICLE_MASTER_MODE_SCM:        texts.SCM,
	pb.VehicleMasterMode_VEHICLE_MASTER_MODE_STEALTH:    texts.Stealth,
}

var quantumTravelWords = map[pb.QuantumTravelState]texts.Word{
	pb.QuantumTravelState_QUANTUM_TRAVEL_STATE_OFF:       texts.QuantumDriveOff,
	pb.QuantumTravelState_QUANTUM_TRAVEL_STATE_IDLE:      texts.QuantumDriveReady,
	pb.QuantumTravelState_QUANTUM_TRAVEL_STATE_ALIGNING:  texts.Aligning,
	pb.QuantumTravelState_QUANTUM_TRAVEL_STATE_TRAVELING: texts.Traveling,
	pb.QuantumTravelState_QUANTUM_TRAVEL_STATE_COOLDOWN:  texts.Cooldown,
}

var lampWords = map[lamp]texts.Word{
	pb.VehicleAnnunciator_ANNUNCIATOR_STATE_NOMINAL:        texts.None,
	pb.VehicleAnnunciator_ANNUNCIATOR_STATE_OFF:            texts.NoPower,
	pb.VehicleAnnunciator_ANNUNCIATOR_STATE_MINOR_FLASHING: texts.Minor,
	pb.VehicleAnnunciator_ANNUNCIATOR_STATE_MINOR_ON:       texts.Minor,
	pb.VehicleAnnunciator_ANNUNCIATOR_STATE_MAJOR_FLASHING: texts.Major,
	pb.VehicleAnnunciator_ANNUNCIATOR_STATE_MAJOR_ON:       texts.Major,
}

var operatorModeWords = map[pb.ActorOperatorMode]texts.Word{
	pb.ActorOperatorMode_ACTOR_OPERATOR_MODE_INACTIVE:           texts.OperatorModeOff,
	pb.ActorOperatorMode_ACTOR_OPERATOR_MODE_FLIGHT:             texts.Flight,
	pb.ActorOperatorMode_ACTOR_OPERATOR_MODE_COMBAT:             texts.Guns,
	pb.ActorOperatorMode_ACTOR_OPERATOR_MODE_TURRET:             texts.Turret,
	pb.ActorOperatorMode_ACTOR_OPERATOR_MODE_MISSILE:            texts.Missiles,
	pb.ActorOperatorMode_ACTOR_OPERATOR_MODE_SCANNING:           texts.Scanning,
	pb.ActorOperatorMode_ACTOR_OPERATOR_MODE_MINING:             texts.Mining,
	pb.ActorOperatorMode_ACTOR_OPERATOR_MODE_QUANTUM_NAVIGATION: texts.Quantum,
	pb.ActorOperatorMode_ACTOR_OPERATOR_MODE_REFUEL:             texts.Refuel,
	pb.ActorOperatorMode_ACTOR_OPERATOR_MODE_SALVAGE:            texts.Salvage,
}

var crewRoleWords = map[pb.ActorCrewRole]texts.Word{
	pb.ActorCrewRole_ACTOR_CREW_ROLE_PILOT:  texts.Pilot,
	pb.ActorCrewRole_ACTOR_CREW_ROLE_GUNNER: texts.Gunner,
	pb.ActorCrewRole_ACTOR_CREW_ROLE_CREW:   texts.Crew,
}

var movementWords = map[pb.ActorLocomotionState]texts.Word{
	pb.ActorLocomotionState_ACTOR_LOCOMOTION_STATE_ON_FOOT: texts.OnFoot,
	pb.ActorLocomotionState_ACTOR_LOCOMOTION_STATE_EVA:     texts.EVA,
	pb.ActorLocomotionState_ACTOR_LOCOMOTION_STATE_SEATED:  texts.Seated,
}

var eventWords = map[pb.GameEvent_GameEventType]texts.Word{
	pb.GameEvent_GAME_EVENT_TYPE_ACTOR_SPAWN:      texts.Spawned,
	pb.GameEvent_GAME_EVENT_TYPE_ACTOR_RESPAWN:    texts.Respawned,
	pb.GameEvent_GAME_EVENT_TYPE_ACTOR_DOWNED:     texts.Downed,
	pb.GameEvent_GAME_EVENT_TYPE_ACTOR_DEAD:       texts.Died,
	pb.GameEvent_GAME_EVENT_TYPE_ACTOR_ENTER_SEAT: texts.EnteredSeat,
	pb.GameEvent_GAME_EVENT_TYPE_ACTOR_LEAVE_SEAT: texts.LeftSeat,
}

var intoxicationWords = map[int32]texts.Word{
	0: texts.Sober,
	1: texts.Mild,
	2: texts.Intoxicated,
	3: texts.Overdosed,
}

var gameModeWords = map[string]texts.Word{
	"SC_Default": texts.PersistentUniverse,
	"EA_Duel":    texts.Duel,
}

var stateNames = map[texts.Word]string{
	texts.Yes:               "yes",
	texts.No:                "no",
	texts.None:              "none",
	texts.Minor:             "minor",
	texts.Major:             "major",
	texts.NoPower:           "no_power",
	texts.WeaponReady:       "ready",
	texts.WeaponNotReady:    "not_ready",
	texts.On:                "on",
	texts.Off:               "off",
	texts.GimbalsLocked:     "on",
	texts.GimbalsUnlocked:   "off",
	texts.Deployed:          "deployed",
	texts.Deploying:         "deploying",
	texts.Retracted:         "retracted",
	texts.Retracting:        "retracting",
	texts.Landed:            "landed",
	texts.Flying:            "flying",
	texts.DoorsOpen:         "open",
	texts.DoorsClosed:       "closed",
	texts.DoorLocksLocked:   "locked",
	texts.DoorLocksUnlocked: "unlocked",
	texts.SCM:               "scm",
	texts.NAV:               "nav",
	texts.Stealth:           "stealth",
	texts.OperatorModeOff:   "off",
	texts.Flight:            "flight",
	texts.Guns:              "guns",
	texts.Turret:            "turret",
	texts.Missiles:          "missiles",
	texts.Scanning:          "scanning",
	texts.Mining:            "mining",
	texts.Quantum:           "quantum",
	texts.Refuel:            "refuel",
	texts.Salvage:           "salvage",
	texts.QuantumDriveOff:   "off",
	texts.QuantumDriveReady: "ready",
	texts.Aligning:          "aligning",
	texts.Traveling:         "traveling",
	texts.Cooldown:          "cooldown",
	texts.OnFoot:            "on_foot",
	texts.EVA:               "eva",
	texts.Seated:            "seated",
}

func symbolOf(id, state string) string {
	if state == "" {
		return ""
	}
	return id + "-" + state
}
