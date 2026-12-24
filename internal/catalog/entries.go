package catalog

import "github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"

type view struct {
	status    string
	inPlay    bool
	situation *situation
	vitals    *pb.ActorVitals
	actor     *pb.ActorState
	ship      *pb.VehicleState
	kept      kept
}

func look(f *pb.TelemetryStreamResponse) view {
	v := view{status: statusOf(f)}
	if f.GetGame().GetState() != pb.GameState_GAME_STATE_IN_GAME || f.GetActor() == nil {
		return v
	}
	v.inPlay = true
	v.vitals = f.GetActor().GetVitals()
	v.actor = f.GetActor().GetState()
	if isSeated(v.actor) {
		v.ship = f.GetVehicle().GetState()
	}
	return v
}

func statusOf(f *pb.TelemetryStreamResponse) string {
	switch f.GetGame().GetState() {
	case pb.GameState_GAME_STATE_FRONT_END:
		return "Menu"
	case pb.GameState_GAME_STATE_LOADING:
		return "Loading"
	case pb.GameState_GAME_STATE_IN_GAME:
		return "In game"
	}
	return LinkConnected.status()
}

func isSeated(a *pb.ActorState) bool {
	return a.GetLocomotion() == pb.ActorLocomotionState_ACTOR_LOCOMOTION_STATE_SEATED
}

type situation struct {
	id, name string
	is       func(*pb.ActorState) bool
}

var situations = []situation{
	{"mining", "Mining", inMode(pb.ActorOperatorMode_ACTOR_OPERATOR_MODE_MINING)},
	{"salvage", "Salvage", inMode(pb.ActorOperatorMode_ACTOR_OPERATOR_MODE_SALVAGE)},
	{"scanning", "Scanning", inMode(pb.ActorOperatorMode_ACTOR_OPERATOR_MODE_SCANNING)},
	{"gunner", "Gunner seat", inRole(pb.ActorCrewRole_ACTOR_CREW_ROLE_GUNNER)},
	{"pilot", "Pilot seat", inRole(pb.ActorCrewRole_ACTOR_CREW_ROLE_PILOT)},
	{"crew", "Crew seat", inRole(pb.ActorCrewRole_ACTOR_CREW_ROLE_CREW)},
	{"on_foot", "On foot or EVA", func(a *pb.ActorState) bool {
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
	id, name string
	on       func(*view) bool
}{
	{"in_game", "In the game", func(v *view) bool { return v.inPlay }},
	{"gear", "Landing gear down", func(v *view) bool { return isOut(v.ship.GetFlight().GetState().GetGear()) }},
	{"shields", "Shields on", func(v *view) bool { return v.ship.GetPower().GetShieldGenerators() }},
	{"quantum", "Quantum drive busy", func(v *view) bool {
		s := v.ship.GetQuantumTravel().GetState()
		return s == pb.QuantumTravelState_QUANTUM_TRAVEL_STATE_ALIGNING ||
			s == pb.QuantumTravelState_QUANTUM_TRAVEL_STATE_TRAVELING
	}},
	{"quantum_ready", "Quantum drive ready", func(v *view) bool {
		return v.ship.GetQuantumTravel().GetState() == pb.QuantumTravelState_QUANTUM_TRAVEL_STATE_IDLE
	}},
	{"lights", "Ship lights on", func(v *view) bool { return v.ship.GetLightsEnabled() }},
	{"power", "Ship power on", func(v *view) bool { return v.ship.GetPower().GetPowerplants() }},
	{"engines", "Engines on", func(v *view) bool { return v.ship.GetPower().GetEngines() }},
	{"weapons_power", "Weapons powered", func(v *view) bool { return v.ship.GetPower().GetWeapons() }},
	{"landed", "Landed", func(v *view) bool { return v.ship.GetFlight().GetState().GetIsLanded() }},
	{"vtol", "VTOL on", func(v *view) bool { return isOut(v.ship.GetFlight().GetState().GetVtol()) }},
	{"decoupled", "Decoupled", func(v *view) bool {
		coupled := v.ship.GetFlight().GetSettings().GetIfcsCoupled()
		return coupled.GetEnabled() && !coupled.GetActive()
	}},
	{"cruise", "Cruise control", func(v *view) bool {
		return v.ship.GetFlight().GetSettings().GetIfcsCruiseMode().GetActive()
	}},
	{"scm", "SCM mode", func(v *view) bool {
		return v.ship.GetMasterMode().GetMode() == pb.VehicleMasterMode_VEHICLE_MASTER_MODE_SCM
	}},
	{"nav", "NAV mode", func(v *view) bool {
		return v.ship.GetMasterMode().GetMode() == pb.VehicleMasterMode_VEHICLE_MASTER_MODE_NAVIGATION
	}},
	{"doors_locked", "Doors locked", func(v *view) bool {
		return v.ship.GetDoors().GetLockState() == pb.VehicleDoorState_DOOR_LOCK_STATE_LOCKED
	}},
	{"missile_warning", "Missile warning", func(v *view) bool {
		s := v.ship.GetAnnunciators().GetMisl()
		return isMinor(s) || isMajor(s)
	}},
	{"warning", "Major warning", func(v *view) bool { return anyLamp(v.ship.GetAnnunciators(), isMajor) }},
	{"caution", "Caution", func(v *view) bool { return anyLamp(v.ship.GetAnnunciators(), isMinor) }},
	{"armistice", "Armistice zone", func(v *view) bool { return v.actor.GetLocation().GetArmisticeZone() }},
	{"crimestat", "CrimeStat", func(v *view) bool { return v.actor.GetCrimeStat() > 0 }},
	{"downed", "Downed", func(v *view) bool { return v.kept.life.downed }},
	{"dead", "Dead", func(v *view) bool { return v.kept.life.dead }},
	{"low_oxygen", "Oxygen low", func(v *view) bool { return part(v.vitals.GetOxygen()) < lowOxygenPart }},
	{"low_fuel", "Fuel low", func(v *view) bool { return v.fuel() < lowFuelPart }},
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

const uninjuredHealth = 100

const statusID = "status"

var values = []struct {
	id, name string
	show     func(*view) (text, color string)
}{
	{statusID, "Connection", func(v *view) (string, string) { return v.status, "" }},
	{"situation", "Situation", func(v *view) (string, string) {
		if v.situation == nil {
			return "", ""
		}
		return v.situation.name, ""
	}},
	{"ship", "Ship", func(v *view) (string, string) {
		return clean(shipName(v.ship.GetName(), v.ship.GetClassName())), ""
	}},
	{"shields", "Shields", func(v *view) (string, string) {
		shields := v.ship.GetShields()
		if shields == nil {
			return "", ""
		}
		if v.ship.GetMasterMode().GetMode() == pb.VehicleMasterMode_VEHICLE_MASTER_MODE_NAVIGATION {
			return "off", colorSwitchedOff
		}
		return level(finite(float64(shields.GetLevel())))
	}},
	{"hull", "Hull", func(v *view) (string, string) {
		if v.ship == nil {
			return "", ""
		}
		return level(optional(v.ship.Health))
	}},
	{"fuel", "Fuel", func(v *view) (string, string) { return level(v.fuel()) }},
	{"quantum_fuel", "Quantum fuel", func(v *view) (string, string) {
		instruments := v.ship.GetFlight().GetInstruments()
		if instruments == nil {
			return "", ""
		}
		return percentText(optional(instruments.QuantumFuel)), ""
	}},
	{"quantum_eta", "Quantum ETA", func(v *view) (string, string) { return v.quantumETA(), "" }},
	{"speed", "Speed", func(v *view) (string, string) { return v.speed(), "" }},
	{"speed_or_eta", "Speed or quantum ETA", func(v *view) (string, string) {
		if eta := v.quantumETA(); eta != "" {
			return "QT " + eta, ""
		}
		return v.speed(), ""
	}},
	{"altitude", "Altitude", func(v *view) (string, string) {
		instruments := v.ship.GetFlight().GetInstruments()
		if instruments == nil {
			return "", ""
		}
		return altitudeText(float64(instruments.GetRadarAltitude())), ""
	}},
	{"health", "Health", func(v *view) (string, string) { return level(current(v.vitals.GetHealth()) / uninjuredHealth) }},
	{"oxygen", "Oxygen", func(v *view) (string, string) { return level(part(v.vitals.GetOxygen())) }},
	{"hunger", "Food", func(v *view) (string, string) { return percentText(part(v.vitals.GetHunger())), "" }},
	{"thirst", "Drink", func(v *view) (string, string) { return percentText(part(v.vitals.GetThirst())), "" }},
	{"body_temp", "Body temperature", func(v *view) (string, string) {
		return bodyTempText(current(v.vitals.GetBodyTemperature())), ""
	}},
	{"location", "Location", func(v *view) (string, string) {
		outermostFirst := v.actor.GetLocation().GetHierarchy()
		if len(outermostFirst) == 0 {
			return "", ""
		}
		innermost := outermostFirst[len(outermostFirst)-1]
		return clean(innermost.GetDisplayName()), ""
	}},
	{"objective", "Mission objective", func(v *view) (string, string) {
		if !isTracked(v.actor.GetTrackedContract()) {
			return "", ""
		}
		return v.kept.objective.text, ""
	}},
	{"credits", "aUEC", func(v *view) (string, string) { return creditsText(v.actor.GetUecBalance()), "" }},
	{"crimestat", "CrimeStat", func(v *view) (string, string) {
		if v.actor == nil {
			return "", ""
		}
		return crimeStatText(v.actor.GetCrimeStat()), ""
	}},
}

func (v *view) quantumETA() string {
	travel := v.ship.GetQuantumTravel()
	if travel.GetState() != pb.QuantumTravelState_QUANTUM_TRAVEL_STATE_TRAVELING {
		return ""
	}
	return etaText(optional(travel.EtaSeconds))
}

func (v *view) speed() string {
	instruments := v.ship.GetFlight().GetInstruments()
	if instruments == nil {
		return ""
	}
	return speedText(float64(instruments.GetSpeed()))
}

func (v *view) fuel() float64 {
	if !v.kept.fuelKnown {
		return unknownNaN
	}
	return hydrogen(v.ship)
}

func hydrogen(ship *pb.VehicleState) float64 {
	instruments := ship.GetFlight().GetInstruments()
	if instruments == nil {
		return unknownNaN
	}
	return finite(float64(instruments.GetHydrogenFuel()))
}
