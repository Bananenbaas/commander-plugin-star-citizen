package catalog

import "github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"

func header(v *view) *pb.FrameHeader           { return v.header }
func game(v *view) *pb.GameFrame               { return v.game }
func vitals(v *view) *pb.ActorVitals           { return v.vitals }
func actor(v *view) *pb.ActorState             { return v.actor }
func environment(v *view) *pb.ActorEnvironment { return v.environment }
func location(v *view) *pb.ActorLocation       { return v.actor.GetLocation() }

func ship(v *view) *pb.VehicleState                    { return v.ship }
func doors(v *view) *pb.VehicleDoorState               { return v.ship.GetDoors() }
func annunciators(v *view) *pb.VehicleAnnunciator      { return v.ship.GetAnnunciators() }
func power(v *view) *pb.VehiclePowerState              { return v.ship.GetPower() }
func masterMode(v *view) *pb.VehicleMasterModeState    { return v.ship.GetMasterMode() }
func quantumTravel(v *view) *pb.VehicleQuantumTravel   { return v.ship.GetQuantumTravel() }
func flightState(v *view) *pb.VehicleFlightState       { return v.ship.GetFlight().GetState() }
func flightSettings(v *view) *pb.VehicleFlightSettings { return v.ship.GetFlight().GetSettings() }
func instruments(v *view) *pb.VehicleFlightInstruments {
	return v.ship.GetFlight().GetInstruments()
}
func gMeter(v *view) *pb.Gauge                   { return instruments(v).GetGMeter() }
func boost(v *view) *pb.VehicleThrusterBoost     { return instruments(v).GetBoost() }
func weapons(v *view) *pb.WeaponsFrame           { return v.weapons }
func weaponSettings(v *view) *pb.WeaponsSettings { return v.weapons.GetSettings() }

func turret(v *view) *pb.TurretFrame { return v.turret }

func feedback(v *view) *pb.ForceFeedbackFrame { return v.feedback }
func pitch(v *view) *pb.AxisFeedback          { return v.feedback.GetAngular().GetX() }
func roll(v *view) *pb.AxisFeedback           { return v.feedback.GetAngular().GetY() }
func yaw(v *view) *pb.AxisFeedback            { return v.feedback.GetAngular().GetZ() }
func lateral(v *view) *pb.AxisFeedback        { return v.feedback.GetLinear().GetX() }
func longitudinal(v *view) *pb.AxisFeedback   { return v.feedback.GetLinear().GetY() }
func vertical(v *view) *pb.AxisFeedback       { return v.feedback.GetLinear().GetZ() }

func debug(v *view) *pb.GameDebugInfo          { return v.game.GetDebug() }
func videoMemory(v *view) *pb.VideoMemory      { return debug(v).GetVram() }
func network(v *view) *pb.NetworkStats         { return debug(v).GetNetwork() }
func gameServer(v *view) *pb.ServerPerformance { return debug(v).GetServer() }

func pausableGame(v *view) *pb.GameFrame {
	if !isInGame(v.game) {
		return nil
	}
	return v.game
}

func occupiedSeat(v *view) *pb.ActorState {
	if !isSeated(v.actor) {
		return nil
	}
	return v.actor
}

func weapon(number int) func(*view) *pb.WeaponState {
	return func(v *view) *pb.WeaponState {
		if list := v.weapons.GetWeapons(); number <= len(list) {
			return list[number-1]
		}
		return nil
	}
}
