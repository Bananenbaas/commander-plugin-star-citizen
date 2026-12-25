package catalog

import (
	"strconv"
	"strings"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/texts"
)

const (
	statusID        = "status"
	numberedWeapons = 8
)

type value struct {
	id     string
	show   show
	group  string
	isSlow bool
}

type valueGroup struct {
	id     string
	isSlow bool
	values []value
}

var values = inOrder(
	valueGroup{id: "flight", values: []value{
		{id: "speed", show: measured(speed, speedText)},
		{id: "speed_or_eta", show: speedOrQuantumTimeLeft},
		{id: "altitude", show: measured(number(instruments, (*pb.VehicleFlightInstruments).GetRadarAltitude), radarAltitudeText)},
		{id: "altitude_sea_level", show: measured(numberIfSent(instruments, func(i *pb.VehicleFlightInstruments) *float32 { return i.Altitude }), seaLevelAltitudeText)},
		{id: "vertical_speed", show: measured(number(instruments, (*pb.VehicleFlightInstruments).GetVerticalSpeedIndicator), verticalSpeedText)},
		{id: "heading", show: measured(number(instruments, (*pb.VehicleFlightInstruments).GetHeading), headingText)},
		{id: "g_force", show: measured(number(gMeter, (*pb.Gauge).GetCurrent), gForceText)},
		{id: "g_force_peak", show: measured(number(gMeter, (*pb.Gauge).GetMax), gForceText)},
	}},
	valueGroup{id: "shields_hull_and_fuel", values: []value{
		{id: "shields", show: shieldLevel(func(s *pb.VehicleShields) (float32, bool) { return s.GetLevel(), true })},
		{id: "shield_front", show: shieldFace(0, 2, 4)},
		{id: "shield_back", show: shieldFace(1, 2, 4)},
		{id: "shield_left", show: shieldFace(2, 4)},
		{id: "shield_right", show: shieldFace(3, 4)},
		{id: "hull", show: coloredLevel(numberIfSent(ship, func(s *pb.VehicleState) *float32 { return s.Health }))},
		{id: "fuel", show: coloredLevel((*view).fuel)},
		{id: "quantum_fuel", show: percentage(numberIfSent(instruments, func(i *pb.VehicleFlightInstruments) *float32 { return i.QuantumFuel }))},
		{id: "boost_reserves", show: percentage(number(boost, (*pb.VehicleThrusterBoost).GetReserves))},
		{id: "boost_critical", show: yesOrNo(boost, (*pb.VehicleThrusterBoost).GetCritical)},
		{id: "boost", show: onOrOff(boost, (*pb.VehicleThrusterBoost).GetEngaged)},
		{id: "boost_output", show: percentage(number(boost, (*pb.VehicleThrusterBoost).GetOutput))},
	}},
	valueGroup{id: "quantum_travel", values: []value{
		{id: "quantum_travel", show: state(quantumTravel, (*pb.VehicleQuantumTravel).GetState, quantumTravelWords)},
		{id: "quantum_destination", show: gameText(quantumTravel, func(q *pb.VehicleQuantumTravel) string { return q.GetDestination().GetDisplayName() })},
		{id: "quantum_eta", show: func(v *view) (string, string) { return etaText(v.texts, quantumSecondsLeft(v)), "" }},
		{id: "quantum_distance", show: measured(numberIfSent(quantumTravel, func(q *pb.VehicleQuantumTravel) *float64 { return q.RemainingDistanceM }), distanceText)},
		{id: "quantum_spool", show: percentage(number(quantumTravel, (*pb.VehicleQuantumTravel).GetSpoolRatio))},
		{id: "quantum_calibration", show: percentage(number(quantumTravel, (*pb.VehicleQuantumTravel).GetCalibrationRatio))},
	}},
	valueGroup{id: "modes_and_activity", values: []value{
		{id: "master_mode", show: state(masterMode, (*pb.VehicleMasterModeState).GetMode, masterModeWords)},
		{id: "master_mode_spool", show: oneOfTwo(masterMode, (*pb.VehicleMasterModeState).GetSpooled, texts.MasterModeReady, texts.Spooling)},
		{id: "operator_mode", show: state(occupiedSeat, (*pb.ActorState).GetOperatorMode, operatorModeWords)},
		{id: "decoupled", show: oneOfTwo(switchableSetting((*pb.VehicleFlightSettings).GetIfcsCoupled), (*pb.Availability).GetActive, texts.Off, texts.On)},
		{id: "situation", show: func(v *view) (string, string) {
			if v.situation == nil {
				return "", ""
			}
			return v.texts.Signals[v.situation.id], ""
		}},
		{id: "crew_role", show: state(occupiedSeat, (*pb.ActorState).GetCrewRole, crewRoleWords)},
		{id: "seat_name", show: gameText(occupiedSeat, func(a *pb.ActorState) string { return readableName(a.GetSeatName()) })},
		{id: "movement", show: state(actor, (*pb.ActorState).GetLocomotion, movementWords)},
		{id: "player_event", show: func(v *view) (string, string) { return v.texts.Words[v.kept.lastEvent], "" }},
	}},
	valueGroup{id: "weapons_and_countermeasures", values: []value{
		{id: "weapon_preset", show: gameText(weapons, (*pb.WeaponsFrame).GetPresetName)},
		{id: "weapon_preset_number", show: gameText(weapons, presetNumber)},
		{id: "weapons_ready", show: composedText(weapons, weaponsReady)},
		{id: "decoys", show: gameText(weapons, chargesOf(pb.Countermeasures_COUNTERMEASURE_TYPE_DECOY))},
		{id: "noise", show: gameText(weapons, chargesOf(pb.Countermeasures_COUNTERMEASURE_TYPE_NOISE))},
		{id: "gimbals", show: oneOfTwo(weaponSettings, (*pb.WeaponsSettings).GetGimbalsLocked, texts.GimbalsLocked, texts.GimbalsUnlocked)},
		{id: "staggered_fire", show: onOrOff(weaponSettings, (*pb.WeaponsSettings).GetStaggeredFire)},
	}},
	valueGroup{id: "weapons_1_to_8", values: weaponValues()},
	valueGroup{id: "hud_and_aiming", values: []value{
		{id: "advanced_hud_scm", show: onOrOff(flightSettings, (*pb.VehicleFlightSettings).GetAdvancedHudEnabledScm)},
		{id: "advanced_hud_nav", show: onOrOff(flightSettings, (*pb.VehicleFlightSettings).GetAdvancedHudEnabledNav)},
		{id: "advanced_hud_labels", show: onOrOff(flightSettings, (*pb.VehicleFlightSettings).GetAdvancedHudLabels)},
		{id: "course_prediction", show: onOrOff(flightSettings, (*pb.VehicleFlightSettings).GetCoursePrediction)},
		{id: "precision_lines", show: onOrOff(weaponSettings, (*pb.WeaponsSettings).GetPrecisionLines)},
		{id: "lag_pips", show: onOrOff(weaponSettings, (*pb.WeaponsSettings).GetUseLagPips)},
		{id: "single_pip", show: onOrOff(weaponSettings, (*pb.WeaponsSettings).GetUseSinglePips)},
		{id: "fading_pips", show: onOrOff(weaponSettings, (*pb.WeaponsSettings).GetUseFadingPips)},
		{id: "magnified_weapon_ui", show: onOrOff(weaponSettings, (*pb.WeaponsSettings).GetMagnifiedUi)},
		{id: "fallback_convergence", show: onOrOff(weaponSettings, (*pb.WeaponsSettings).GetFallbackConvergenceDistance)},
	}},
	valueGroup{id: "warnings_and_faults", values: []value{
		{id: "missile_warning", show: state(annunciators, (*pb.VehicleAnnunciator).GetMisl, lampWords)},
		{id: "hit_warning", show: state(annunciators, (*pb.VehicleAnnunciator).GetHit, lampWords)},
		{id: "proximity_warning", show: state(annunciators, (*pb.VehicleAnnunciator).GetProx, lampWords)},
		{id: "shield_warning", show: state(annunciators, (*pb.VehicleAnnunciator).GetShld, lampWords)},
		{id: "weapon_warning", show: state(annunciators, (*pb.VehicleAnnunciator).GetWpn, lampWords)},
		{id: "power_warning", show: state(annunciators, (*pb.VehicleAnnunciator).GetPwr, lampWords)},
		{id: "thruster_warning", show: state(annunciators, (*pb.VehicleAnnunciator).GetThr, lampWords)},
		{id: "cooling_warning", show: state(annunciators, (*pb.VehicleAnnunciator).GetCool, lampWords)},
		{id: "quantum_drive_warning", show: state(annunciators, (*pb.VehicleAnnunciator).GetQdrv, lampWords)},
		{id: "radar_warning", show: state(annunciators, (*pb.VehicleAnnunciator).GetRadr, lampWords)},
	}},
	valueGroup{id: "ship", values: []value{
		{id: "gear", show: state(flightState, (*pb.VehicleFlightState).GetGear, deploymentWords)},
		{id: "landed", show: oneOfTwo(flightState, (*pb.VehicleFlightState).GetIsLanded, texts.Landed, texts.Flying)},
		{id: "lights", show: onOrOff(ship, (*pb.VehicleState).GetLightsEnabled)},
		{id: "doors", show: state(doors, (*pb.VehicleDoorState).GetOpenState, doorWords)},
		{id: "door_locks", show: state(doors, (*pb.VehicleDoorState).GetLockState, doorLockWords)},
		{id: "vtol", show: state(flightState, (*pb.VehicleFlightState).GetVtol, deploymentWords)},
		{id: "transformation", show: state(flightState, (*pb.VehicleFlightState).GetTransformation, deploymentWords)},
		{id: "light_amplification", show: nightVision},
		{id: "ship", show: gameText(ship, func(s *pb.VehicleState) string { return shipName(s.GetName(), s.GetClassName()) })},
		{id: "ship_manufacturer", show: gameText(ship, (*pb.VehicleState).GetManufacturer)},
		{id: "vehicle_type", show: state(ship, (*pb.VehicleState).GetType, vehicleTypeWords)},
	}},
	valueGroup{id: "location_and_environment", values: []value{
		{id: "location", show: gameText(location, innermostPlace)},
		{id: "location_path", show: composedText(location, everyPlace)},
		{id: "star_system", show: gameText(location, outermostPlace)},
		{id: "armistice", show: yesOrNo(location, (*pb.ActorLocation).GetArmisticeZone)},
		{id: "crimestat", show: gameText(actor, func(a *pb.ActorState) string { return crimeStatText(a.GetCrimeStat()) })},
		{id: "jurisdiction", show: gameText(location, func(l *pb.ActorLocation) string { return l.GetJurisdiction().GetDisplayName() })},
		{id: "breathable", show: yesOrNo(environment, (*pb.ActorEnvironment).GetBreathableAtmosphere)},
		{id: "external_temp", show: measured(number(environment, (*pb.ActorEnvironment).GetExternalTemperature), outsideTemperatureText)},
		{id: "pressure", show: measured(number(vitals, (*pb.ActorVitals).GetPressure), pressureText)},
		{id: "atmospheric_density", show: measured(number(instruments, (*pb.VehicleFlightInstruments).GetAtmosphericDensity), densityText)},
		{id: "gravity", show: measured(number(vitals, (*pb.ActorVitals).GetGravity), gravityText)},
		{id: "radiation", show: measured(number(environment, (*pb.ActorEnvironment).GetAmbientRadiationRate), radiationText)},
	}},
	valueGroup{id: "contracts_and_money", values: []value{
		{id: "credits", show: func(v *view) (string, string) { return creditsText(v.texts, v.actor.GetUecBalance()), "" }},
		{id: "objective", show: gameText(trackedContract, func(c *contractTexts) string { return c.objective })},
		{id: "objectives_completed", show: composedText(trackedContract, objectivesCompleted)},
		{id: "contract_time_left", show: contractTimeLeft},
		{id: "contract", show: gameText(trackedContract, func(c *contractTexts) string { return c.title })},
		{id: "contract_giver", show: gameText(trackedContract, func(c *contractTexts) string { return c.giver })},
	}},
	valueGroup{id: "health", values: []value{
		{id: "health", show: coloredLevel(func(v *view) float64 { return current(v.vitals.GetHealth()) / uninjuredHealth })},
		{id: "hunger", show: percentage(func(v *view) float64 { return part(v.vitals.GetHunger()) })},
		{id: "thirst", show: percentage(func(v *view) float64 { return part(v.vitals.GetThirst()) })},
		{id: "oxygen", show: coloredLevel(func(v *view) float64 { return part(v.vitals.GetOxygen()) })},
		{id: "heart_rate", show: measured(number(vitals, (*pb.ActorVitals).GetHeartRate), heartRateText)},
		{id: "body_temp", show: measured(func(v *view) float64 { return current(v.vitals.GetBodyTemperature()) }, bodyTemperatureText)},
		{id: "intoxication", show: state(vitals, (*pb.ActorVitals).GetIntoxicationLevel, intoxicationWords)},
	}},
	valueGroup{id: "flight_settings", values: []value{
		{id: "cruise", show: setting((*pb.VehicleFlightSettings).GetIfcsCruiseMode)},
		{id: "speed_limiter", show: setting((*pb.VehicleFlightSettings).GetIfcsSpeedLimiter)},
		{id: "g_safe", show: setting((*pb.VehicleFlightSettings).GetIfcsGSafe)},
		{id: "g_safe_disabled_by_boost", show: yesOrNo(flightSettings, (*pb.VehicleFlightSettings).GetIfcsGSafeDisabledByBoost)},
		{id: "spacebrake_boost", show: yesOrNo(flightSettings, (*pb.VehicleFlightSettings).GetIfcsSpacebreakEnablesBoost)},
		{id: "esp", show: setting((*pb.VehicleFlightSettings).GetIfcsEsp)},
		{id: "proximity_assist", show: setting((*pb.VehicleFlightSettings).GetIfcsProximityAssist)},
		{id: "proximity_assist_landing", show: setting((*pb.VehicleFlightSettings).GetIfcsProximityAssistLanding)},
		{id: "stability_assist", show: setting((*pb.VehicleFlightSettings).GetIfcsStability)},
		{id: "gravity_compensation", show: setting((*pb.VehicleFlightSettings).GetIfcsGravityCompensation)},
		{id: "wind_compensation", show: setting((*pb.VehicleFlightSettings).GetIfcsWindCompensation)},
		{id: "command_behavior", show: setting((*pb.VehicleFlightSettings).GetIfcsCommandBehaviour)},
		{id: "ifcs_core", show: setting((*pb.VehicleFlightSettings).GetIfcsCore)},
	}},
	valueGroup{id: "power", values: []value{
		{id: "power", show: onOrOff(power, (*pb.VehiclePowerState).GetPowerplants)},
		{id: "engines", show: onOrOff(power, (*pb.VehiclePowerState).GetEngines)},
		{id: "weapons_power", show: onOrOff(power, (*pb.VehiclePowerState).GetWeapons)},
		{id: "shield_generators", show: onOrOff(power, (*pb.VehiclePowerState).GetShieldGenerators)},
		{id: "shield_emitters", show: onOrOff(power, (*pb.VehiclePowerState).GetShieldEmitters)},
		{id: "coolers", show: onOrOff(power, (*pb.VehiclePowerState).GetCoolers)},
		{id: "sensors", show: onOrOff(power, (*pb.VehiclePowerState).GetSensors)},
		{id: "life_support", show: onOrOff(power, (*pb.VehiclePowerState).GetLifeSupport)},
		{id: "gravity_generators", show: onOrOff(power, (*pb.VehiclePowerState).GetGravityGenerators)},
	}},
	valueGroup{id: "game_session", values: []value{
		{id: statusID, show: func(v *view) (string, string) { return v.texts.Words[v.status], "" }},
		{id: "player_name", show: gameText(actor, (*pb.ActorState).GetPlayerName)},
		{id: "game_mode", show: gameMode},
		{id: "pause_menu", show: oneOfTwo(pausableGame, (*pb.GameFrame).GetMenuOpen, texts.PauseMenuOpen, texts.PauseMenuClosed)},
		{id: "universe_time", show: func(v *view) (string, string) {
			return dateAndTimeText(v.texts, debug(v).GetUniverseTimeUnixMs()), ""
		}},
		{id: "server_time", show: func(v *view) (string, string) {
			return serverTimeText(v.texts, header(v).GetGameTimeUnixMs()), ""
		}},
		{id: "shard", show: gameText(debug, shard)},
	}},
	valueGroup{id: "performance_and_network", isSlow: true, values: []value{
		{id: "fps", show: measured(number(debug, (*pb.GameDebugInfo).GetFps), framesPerSecondText)},
		{id: "frame_time", show: measured(number(debug, (*pb.GameDebugInfo).GetFrameTimeMs), frameTimeText)},
		{id: "main_thread_time", show: measured(number(debug, (*pb.GameDebugInfo).GetMainThreadMs), frameTimeText)},
		{id: "render_thread_time", show: measured(number(debug, (*pb.GameDebugInfo).GetRenderThreadMs), frameTimeText)},
		{id: "gpu_frame_time", show: measured(numberIfSent(debug, func(d *pb.GameDebugInfo) *float32 { return d.GpuMs }), frameTimeText)},
		{id: "video_memory_used", show: measured(number(videoMemory, (*pb.VideoMemory).GetUsedMb), memoryText)},
		{id: "video_memory_budget", show: measured(number(videoMemory, (*pb.VideoMemory).GetBudgetMb), memoryText)},
		{id: "server_ping", show: measured(number(network, (*pb.NetworkStats).GetPingMs), pingText)},
		{id: "packet_loss", show: measured(number(network, (*pb.NetworkStats).GetPacketLossPercent), packetLossText)},
		{id: "network_received", show: measured(number(network, (*pb.NetworkStats).GetBitsPerSecondIn), dataRateText)},
		{id: "network_sent", show: measured(number(network, (*pb.NetworkStats).GetBitsPerSecondOut), dataRateText)},
		{id: "server_fps", show: measured(number(gameServer, (*pb.ServerPerformance).GetFps), framesPerSecondText)},
		{id: "server_frame_time_min", show: measured(number(gameServer, (*pb.ServerPerformance).GetMinFrameTimeMs), frameTimeText)},
		{id: "server_frame_time_max", show: measured(number(gameServer, (*pb.ServerPerformance).GetMaxFrameTimeMs), frameTimeText)},
		{id: "server_hitches", show: measured(number(gameServer, (*pb.ServerPerformance).GetHitchCount), hitchesText)},
	}},
	valueGroup{id: "force_feedback", isSlow: true, values: []value{
		{id: "ff_pitch_resistance", show: coarsePercentage(number(pitch, (*pb.AxisFeedback).GetResistance))},
		{id: "ff_pitch_damping", show: coarsePercentage(number(pitch, (*pb.AxisFeedback).GetDamping))},
		{id: "ff_roll_resistance", show: coarsePercentage(number(roll, (*pb.AxisFeedback).GetResistance))},
		{id: "ff_roll_damping", show: coarsePercentage(number(roll, (*pb.AxisFeedback).GetDamping))},
		{id: "ff_yaw_resistance", show: coarsePercentage(number(yaw, (*pb.AxisFeedback).GetResistance))},
		{id: "ff_yaw_damping", show: coarsePercentage(number(yaw, (*pb.AxisFeedback).GetDamping))},
		{id: "ff_lateral_resistance", show: coarsePercentage(number(lateral, (*pb.AxisFeedback).GetResistance))},
		{id: "ff_lateral_damping", show: coarsePercentage(number(lateral, (*pb.AxisFeedback).GetDamping))},
		{id: "ff_longitudinal_resistance", show: coarsePercentage(number(longitudinal, (*pb.AxisFeedback).GetResistance))},
		{id: "ff_longitudinal_damping", show: coarsePercentage(number(longitudinal, (*pb.AxisFeedback).GetDamping))},
		{id: "ff_vertical_resistance", show: coarsePercentage(number(vertical, (*pb.AxisFeedback).GetResistance))},
		{id: "ff_vertical_damping", show: coarsePercentage(number(vertical, (*pb.AxisFeedback).GetDamping))},
		{id: "ff_gunfire", show: coarsePercentage(number(feedback, (*pb.ForceFeedbackFrame).GetGunfire))},
		{id: "ff_stick_shaker", show: coarsePercentage(number(feedback, (*pb.ForceFeedbackFrame).GetStickShaker))},
	}},
)

func inOrder(groups ...valueGroup) []value {
	var all []value
	for _, g := range groups {
		for _, v := range g.values {
			v.group, v.isSlow = g.id, g.isSlow
			all = append(all, v)
		}
	}
	return all
}

func weaponValues() []value {
	var all []value
	for i := 1; i <= numberedWeapons; i++ {
		id := "weapon_" + strconv.Itoa(i)
		all = append(all,
			value{id: id + "_name", show: gameText(weapon(i), func(w *pb.WeaponState) string { return readableName(w.GetName()) })},
			value{id: id + "_status", show: weaponStatus(weapon(i))},
			value{id: id + "_in_preset", show: yesOrNo(weapon(i), (*pb.WeaponState).GetContainedInPreset)},
		)
	}
	return all
}

func weaponStatus(from func(*view) *pb.WeaponState) show {
	return func(v *view) (string, string) {
		w := from(v)
		switch {
		case w == nil:
			return "", ""
		case !w.GetIsPowered():
			return v.texts.Words[texts.NoPower], ""
		case !w.GetReadyToFire():
			return v.texts.Words[texts.WeaponNotReady], ""
		}
		return v.texts.Words[texts.WeaponReady], ""
	}
}

func presetNumber(w *pb.WeaponsFrame) string {
	number := uint64(w.GetPresetIndex()) + 1
	if number > maxPresetNumber {
		return ""
	}
	return strconv.FormatUint(number, 10)
}

func weaponsReady(t *texts.Texts, w *pb.WeaponsFrame) string {
	all, ready := w.GetWeapons(), 0
	if len(all) == 0 {
		return ""
	}
	for _, one := range all {
		if one.GetReadyToFire() {
			ready++
		}
	}
	return t.Fill(texts.PartOfTotal, strconv.Itoa(ready), strconv.Itoa(len(all)))
}

func chargesOf(kind pb.Countermeasures_CountermeasureType) func(*pb.WeaponsFrame) string {
	return func(w *pb.WeaponsFrame) string {
		pods, charges := 0, uint64(0)
		for _, pod := range w.GetCountermeasures() {
			if pod.GetType() == kind {
				pods++
				charges += uint64(pod.GetAmount())
			}
		}
		if pods == 0 || charges > maxCharges {
			return ""
		}
		return strconv.FormatUint(charges, 10)
	}
}

func shieldLevel(get func(*pb.VehicleShields) (part float32, present bool)) show {
	return func(v *view) (string, string) {
		shields := v.ship.GetShields()
		if shields == nil {
			return "", ""
		}
		part, present := get(shields)
		switch {
		case !present:
			return "", ""
		case masterMode(v).GetMode() == pb.VehicleMasterMode_VEHICLE_MASTER_MODE_NAVIGATION:
			return v.texts.Words[texts.ShieldsOff], colorSwitchedOff
		}
		return level(v.texts, finite(float64(part)))
	}
}

func shieldFace(index int, layoutsWithIt ...int) show {
	return shieldLevel(func(s *pb.VehicleShields) (float32, bool) {
		faces := s.GetFaces()
		for _, count := range layoutsWithIt {
			if len(faces) == count {
				return faces[index], true
			}
		}
		return 0, false
	})
}

var (
	turretNightVision = onOrOff(turret, (*pb.TurretFrame).GetLightAmplification)
	shipNightVision   = onOrOff(flightSettings, (*pb.VehicleFlightSettings).GetFlightLightAmplification)
)

func nightVision(v *view) (text, color string) {
	if v.turret != nil {
		return turretNightVision(v)
	}
	return shipNightVision(v)
}

func innermostPlace(l *pb.ActorLocation) string {
	outermostFirst := l.GetHierarchy()
	if len(outermostFirst) == 0 {
		return ""
	}
	return outermostFirst[len(outermostFirst)-1].GetDisplayName()
}

func outermostPlace(l *pb.ActorLocation) string {
	outermostFirst := l.GetHierarchy()
	if len(outermostFirst) == 0 {
		return ""
	}
	return outermostFirst[0].GetDisplayName()
}

func everyPlace(t *texts.Texts, l *pb.ActorLocation) string {
	places := l.GetHierarchy()
	path := ""
	for _, place := range places[:min(len(places), mostPlacesShown)] {
		name := clean(place.GetDisplayName())
		switch {
		case path == "":
			path = name
		case name != "":
			path = t.Fill(texts.PlaceInPlace, path, name)
		}
	}
	return path
}

func gameMode(v *view) (text, color string) {
	id := startOfName(v.game.GetGameMode())
	if word, known := gameModeWords[id]; known {
		return v.texts.Words[word], ""
	}
	return clean(strings.ReplaceAll(id, "_", " ")), ""
}

func shard(d *pb.GameDebugInfo) string {
	if name := clean(d.GetShardName()); name != "" {
		return name
	}
	return d.GetShardId()
}

var speed = number(instruments, (*pb.VehicleFlightInstruments).GetSpeed)

func speedOrQuantumTimeLeft(v *view) (text, color string) {
	if left := quantumSecondsLeft(v); isShownAsETA(left) {
		return v.texts.Fill(texts.QuantumTimeLeft, etaText(v.texts, left)), ""
	}
	return speedText(v.texts, speed(v)), ""
}

func quantumSecondsLeft(v *view) float64 {
	travel := v.ship.GetQuantumTravel()
	if travel.GetState() != pb.QuantumTravelState_QUANTUM_TRAVEL_STATE_TRAVELING {
		return unknownNaN
	}
	return ifSent(travel.EtaSeconds)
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
