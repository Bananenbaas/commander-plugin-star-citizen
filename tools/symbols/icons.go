package main

import (
	"strconv"
	"strings"
)

type icon struct {
	ids  []string
	mark mark
}

func one(ids string, m mark) []icon { return []icon{{strings.Fields(ids), m}} }

func switchable(action, others string, m mark) []icon {
	return joinedIcons(
		one(action+" "+others, m),
		one(action+"_on", withBadge(m, switchedOn())),
		one(action+"_off", withBadge(m, switchedOff())))
}

func movable(action, others string, m mark) []icon {
	return joinedIcons(
		one(action+" "+others, m),
		one(action+"_deploy", withBadge(m, deployed())),
		one(action+"_retract", withBadge(m, retracted())))
}

func adjustable(action string, m mark) []icon {
	return joinedIcons(one(action+"_increase", withBadge(m, more())), one(action+"_decrease", withBadge(m, less())))
}

func force(axis string, m mark) []icon {
	return joinedIcons(one("ff_"+axis+"_resistance", withBadge(m, resisting())), one("ff_"+axis+"_damping", withBadge(m, damping())))
}

func joinedIcons(lists ...[]icon) []icon {
	var all []icon
	for _, list := range lists {
		all = append(all, list...)
	}
	return all
}

func icons() []icon {
	return joinedIcons(shipIcons(), flightIcons(), weaponIcons(), warningIcons(), workIcons(), playerIcons(), gameIcons(), emoteIcons())
}

func shipIcons() []icon {
	return joinedIcons(
		movable("gear", "", gearMark()), movable("wings", "transformation", wingsMark()),
		switchable("lights", "", lightsMark()), switchable("vtol", "", vtolMark()), switchable("night_vision", "light_amplification", eyeMark()),
		one("doors", doorsMark()), one("doors_open", doorsOpenMark()), one("doors_close", doorsCloseMark()),
		one("door_locks", withBadge(padlockMark(), swapped())), one("door_locks_lock", padlockMark()), one("door_locks_unlock", openPadlockMark()),
		one("port_locks", withBadge(portMark(padlockMark()), swapped())), one("port_locks_lock", portMark(padlockMark())), one("port_locks_unlock", portMark(openPadlockMark())),
		one("ship", sideMark()), one("ship_manufacturer", factoryMark()), one("vehicle_type", vehicleMark()), one("landed", landedMark()),
		one("hull", hullMark()), one("fuel", fuelMark()), one("quantum_fuel", quantumFuelMark()),
		one("boost_reserves", flameMark()), one("boost_critical", withBadge(flameMark(), warned())),
		one("boost", chevronsMark()), one("boost_output", withBadge(chevronsMark(), filled())),
		one("shields", shieldMark()), one("shield_front", shieldSideMark(0)), one("shield_right", shieldSideMark(90)),
		one("shield_back", shieldSideMark(180)), one("shield_left", shieldSideMark(270)),
		switchable("power", "", powerMark()), switchable("engines_power", "engines", thrusterMark()),
		switchable("weapons_power", "", withBadgeAtTop(gunMark())), switchable("shields_power", "shield_generators", withBadgeAtTop(shieldMark())),
		one("shield_emitters", emitterMark()), one("coolers", snowflakeMark()), one("sensors", radarMark()),
		one("life_support", lungsMark()), one("gravity_generators", withBadge(gravityMark(), powered())),
		one("flight_ready", readyMark()), one("status", statusMark()), one("situation", situationMark()),
	)
}

func flightIcons() []icon {
	return joinedIcons(
		one("speed", speedMark()), one("speed_or_eta", withBadge(speedMark(), timed())),
		one("altitude", altitudeMark()), one("altitude_sea_level", seaLevelMark()), one("vertical_speed", verticalSpeedMark()), one("heading", compassMark()),
		one("g_force", weightMark()), one("g_force_peak", withBadge(weightMark(), peaked())), one("reset_peak_g_force", withBadge(weightMark(), reset())),
		switchable("cruise", "", withBadgeAtTopLeft(speedMark())),
		switchable("speed_limiter", "", limiterMark()), adjustable("speed_limiter", limiterMark()),
		switchable("g_safe", "", withBadgeAtTopOf(weightMark(), protected())),
		one("g_safe_disabled_by_boost", withBadge(weightMark(), boosted())), one("spacebrake_boost", withBadge(brakeMark(), boosted())),
		one("esp", withBadge(stickMark(), aimed())),
		switchable("proximity_assist", "", proximityMark()), one("proximity_assist_landing", proximityLandingMark()),
		switchable("stability_assist", "", levelMark()), switchable("gravity_compensation", "", hoverMark()), switchable("wind_compensation", "", windMark()),
		switchable("auto_flaps", "command_behavior", flapMark()), switchable("flight_computer", "ifcs_core", chipMark()),
		one("quantum_travel", quantumStatusMark()), one("quantum_drive", withBadge(quantumMark(), swapped())), one("quantum_mode", quantumMark()),
		one("quantum_destination", planetMark()), one("quantum_eta", etaMark()), one("quantum_distance", distanceMark()),
		one("quantum_spool", spoolMark()), one("quantum_calibration", calibrationMark()),
		one("master_mode", masterModeMark()), one("master_mode_scm", maneuverMark()), one("master_mode_nav", navigationMark()), one("master_mode_spool", withBadge(masterModeMark(), timed())),
		one("operator_mode", modesMark()), one("operator_mode_next", withBadge(modesMark(), next())), one("operator_mode_previous", withBadge(modesMark(), previous())),
		one("flight_mode", stickMark()), one("guns_mode", crosshairMark()), one("scan_mode", radarMarkWithSweep()), one("refuel_mode", pumpMark()),
		one("mining_mode", miningMark()), one("salvage_mode", salvageMark()),
		switchable("decoupled", "", linkMark()),
		one("atc_landing", towerMark()), one("atc_cargo", withBadge(crateMark(), next())), one("docking_request", dockingMark()), one("hail_target", callMark()),
	)
}

func weaponIcons() []icon {
	all := joinedIcons(
		one("weapon_preset", rowsMark()), one("weapon_preset_number", presetNumberMark()), one("weapons_ready", withBadge(gunMark(), switchedOn())),
		one("decoys", flareMark()), one("noise", noiseMark()),
		switchable("gimbal_lock", "gimbals", withBadgeAtTopOf(gimbalMark(), locked())), switchable("staggered_fire", "", bulletsMark()),
		switchable("advanced_hud", "", hudMark()), one("advanced_hud_scm", withBadge(hudMark(), aimed())),
		one("advanced_hud_nav", withBadge(hudMark(), steered())), one("advanced_hud_labels", withBadge(hudMark(), tagged())),
		one("course_prediction", courseMark()), switchable("precision_lines", "", precisionMark()), switchable("lag_pips", "", lagMark()),
		one("single_pip", onePipMark()), one("pip_mode", pipGroupMark()), one("pip_mode_per_weapon", pipPerWeaponMark()), one("pip_mode_per_weapon_type", pipPerTypeMark()),
		switchable("fading_pips", "", fadingMark()), switchable("magnified_weapon_ui", "", magnifierMark()), one("fallback_convergence", convergenceMark()),
	)
	for n := 1; n <= 8; n++ {
		id := "weapon_" + strconv.Itoa(n)
		all = joinedIcons(all,
			one(id+"_name", withBadge(gunMark(), numbered(n))),
			one(id+"_status", withBadge(heartlineMark(), numbered(n))),
			one(id+"_in_preset", withBadge(rowsMark(), numbered(n))))
	}
	for n := 1; n <= 3; n++ {
		number := strconv.Itoa(n)
		all = joinedIcons(all,
			one("remote_turret_"+number, withBadge(turretMark(), numbered(n))),
			one("mining_module_"+number, withBadge(canisterMark(), numbered(n))))
	}
	return all
}

func warningIcons() []icon {
	warning := func(id string, m mark) []icon { return one(id, withBadge(m, warned())) }
	return joinedIcons(
		warning("missile_warning", missileMark()), warning("hit_warning", impactMark()), warning("proximity_warning", proximityMark()),
		warning("shield_warning", shieldMark()), warning("weapon_warning", gunMark()), warning("power_warning", boltMark()),
		warning("thruster_warning", thrusterMark()), warning("cooling_warning", snowflakeMark()),
		warning("quantum_drive_warning", quantumMark()), warning("radar_warning", radarMark()),
		one("self_destruct", burstMark()), one("eject", ejectMark()), one("emergency_exit", exitMark()), one("jettison", jettisonMark()),
	)
}

func workIcons() []icon {
	return joinedIcons(
		one("scan", withBadge(radarMark(), next())), one("ping", pingMark()), adjustable("scan_angle", coneMark()),
		one("mining_laser_type", withBadge(beamMark(), swapped())), one("mining_module_permanent", beamPowerMark()),
		one("salvage_heads_all", headsMark(true, true)), one("salvage_head_left", headsMark(true, false)), one("salvage_head_right", headsMark(false, true)),
		one("salvage_fracture", crackedMark()), one("salvage_disintegrate", dissolvingMark()),
		one("salvage_modifier", withBadge(salvageMark(), next())), one("salvage_modifier_left", withBadge(headsMark(true, false), next())),
		one("salvage_modifier_right", withBadge(headsMark(false, true), next())), one("salvage_modifier_structural", withBadge(crackedMark(), next())),
		adjustable("salvage_beam_spacing", spacingMark()), one("salvage_beam_axis", beamAxisMark()),
		one("salvage_gimbal", withBadge(gimbalMark(), swapped())), one("salvage_gimbal_reset", withBadge(gimbalMark(), reset())),
		adjustable("tractor_beam_distance", tractorMark()),
	)
}

func playerIcons() []icon {
	return joinedIcons(
		one("crew_role", personMark()), one("seat_name", seatMark()), one("movement", walker()), one("player_event", flagMark()), one("player_name", cardMark()),
		one("location", pinMark()), one("location_path", routeMark()), one("star_system", systemMark()), one("armistice", peaceMark()),
		one("crimestat", cuffsMark()), one("jurisdiction", scalesMark()), one("breathable", leafMark()), one("external_temp", thermometerMark()),
		one("pressure", pressureMark()), one("atmospheric_density", densityMark()), one("gravity", gravityMark()), one("radiation", radiationMark()),
		one("credits", coinMark()), one("objective", targetMark()), one("objectives_completed", checklistMark()), one("contract", documentMark()),
		one("contract_time_left", withBadge(documentMark(), timed())), one("contract_giver", withBadge(documentMark(), personal())),
		one("health", plusMark()), one("hunger", foodMark()), one("thirst", glassMark()), one("oxygen", moleculeMark()), one("heart_rate", heartbeatMark()),
		one("body_temp", withBadge(thermometerMark(), personal())), one("intoxication", cocktailMark()),
		one("mobiglas", wristMark()), one("starmap", mapMark()), one("inventory", backpackMark()), one("flashlight", torchMark()),
		one("helmet", helmetMark()), one("wipe_visor", wipeMark()),
		one("push_to_talk", micMark()), one("push_to_talk_proximity", nearbyMicMark()), one("audio_channel_next", withBadge(speakerMark(), next())), one("selfie_cam", cameraMark()),
		one("head_tracking", headTrackingMark()), one("head_tracking_recenter", withBadge(headTrackingMark(), centered())),
		one("vr", headsetMark()), one("vr_theater_mode", theaterMark()), one("vr_recenter", withBadge(headsetMark(), centered())),
	)
}

func gameIcons() []icon {
	return joinedIcons(
		one("game_mode", gamepadMark()), one("pause_menu", pauseMark()), one("universe_time", calendarMark()), one("server_time", withBadge(serverMark(), timed())), one("shard", shardMark()),
		one("fps", graphScreenMark()), one("frame_time", withBadge(filmMark(), timed())), one("main_thread_time", withBadge(chipMark(), timed())),
		one("render_thread_time", withBadge(cubeMark(), timed())), one("gpu_frame_time", withBadge(graphicsCardMark(), timed())),
		one("video_memory_used", withBadge(memoryMark(), filled())), one("video_memory_budget", memoryMark()),
		one("server_ping", roundTripMark()), one("packet_loss", withBadge(crateMark(), switchedOff())), one("network_received", downloadMark()), one("network_sent", uploadMark()),
		one("server_fps", serverMark()), one("server_frame_time_min", withBadge(serverMark(), deployed())), one("server_frame_time_max", withBadge(serverMark(), retracted())),
		one("server_hitches", withBadge(serverMark(), warned())),
		force("pitch", pitchMark()), force("roll", rollMark()), force("yaw", yawMark()), force("lateral", lateralMark()), force("longitudinal", longitudinalMark()), force("vertical", verticalMark()),
		one("ff_gunfire", recoilMark()), one("ff_stick_shaker", shakerMark()),
	)
}

func emoteIcons() []icon {
	var all []icon
	for id, m := range map[string]mark{
		"wave": waveMark(), "greet": greetMark(), "salute": saluteMark(), "agree": thumbMark(), "disagree": thumbDownMark(), "point": pointingMark(),
		"come": comeMark(), "wait": stopMark(), "clap": clapMark(), "cheer": cheerMark(), "dance": danceMark(), "laugh": laughMark(), "bow": bowMark(),
		"launch": withBadge(rocketMark(), switchedOn()), "at_ease": atEaseMark(), "attention": attentionMark(), "sit": sitMark(), "sleep": sleepMark(),
		"whistle": whistleMark(), "flex": flexMark(), "flirt": flirtMark(), "gloat": gloatMark(), "taunt": tauntMark(), "threaten": fistMark(),
		"rude": rudeMark(), "chicken": chickenMark(), "angry": angryMark(), "cry": cryMark(), "bored": boredMark(), "blah": blahMark(),
		"burp": burpMark(), "gasp": gaspMark(), "smell": smellMark(), "failure": kickMark(),
	} {
		all = append(all, icon{[]string{"emote_" + id}, m})
	}
	return all
}
