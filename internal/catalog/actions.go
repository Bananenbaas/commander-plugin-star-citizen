package catalog

type Action struct {
	ID   string
	Name string
	Game string
}

var Actions = []Action{
	{"gear", "Landing gear", "v_toggle_landing_system"},
	{"lights", "Ship lights", "v_lights"},
	{"flight_ready", "Flight ready", "v_flightready"},
	{"vtol", "VTOL", "v_vtol_toggle"},
	{"power", "Power", "v_power_toggle"},
	{"shields_power", "Shields power", "v_power_toggle_shields"},
	{"weapons_power", "Weapons power", "v_power_toggle_weapons"},
	{"engines_power", "Engines power", "v_power_toggle_thrusters"},
	{"decoupled", "Decoupled", "v_ifcs_vector_decoupling_toggle"},
	{"cruise", "Cruise control", "v_ifcs_throttle_swap_mode"},
	{"master_mode", "Master mode", "v_master_mode_cycle"},
	{"quantum_drive", "Quantum drive", "v_toggle_qdrive_engagement"},
	{"quantum_mode", "Quantum mode", "v_set_quantum_mode"},
	{"flight_mode", "Flight mode", "v_set_flight_mode"},
	{"guns_mode", "Guns mode", "v_set_guns_mode"},
	{"mining_mode", "Mining mode", "v_set_mining_mode"},
	{"salvage_mode", "Salvage mode", "v_set_salvage_mode"},
	{"scan_mode", "Scan mode", "v_set_scan_mode"},
	{"scan", "Scan", "v_scanning_trigger_scan"},
	{"ping", "Ping", "v_invoke_ping"},
	{"mining_module_1", "Mining module 1", "v_mining_use_consumable1"},
	{"mining_module_2", "Mining module 2", "v_mining_use_consumable2"},
	{"mining_module_3", "Mining module 3", "v_mining_use_consumable3"},
	{"mining_module_permanent", "Permanent mining module", "v_mining_use_permanent_modifier"},
	{"mining_laser_type", "Mining laser type", "v_toggle_mining_laser_type"},
	{"jettison", "Jettison volatile cargo", "v_jettison_volatile_cargo"},
	{"salvage_fracture", "Salvage tool: fracture", "v_salvage_focus_fracture"},
	{"salvage_disintegrate", "Salvage tool: disintegrate", "v_salvage_focus_disintegrate"},
	{"salvage_heads_all", "Salvage: all heads", "v_salvage_focus_all_heads"},
	{"salvage_head_left", "Salvage: left head", "v_salvage_focus_left"},
	{"salvage_head_right", "Salvage: right head", "v_salvage_focus_right"},
	{"salvage_modifier", "Salvage: next modifier", "v_salvage_cycle_modifiers_focused"},
	{"salvage_gimbal", "Salvage: gimbal mode", "v_salvage_toggle_gimbal_mode"},
	{"night_vision", "Night vision", "v_light_amplification_toggle"},
	{"atc_landing", "ATC: landing", "v_atc_request"},
	{"atc_cargo", "ATC: cargo", "v_atc_loading_area_request"},
}

func ActionByID(id string) (Action, bool) {
	for _, a := range Actions {
		if a.ID == id {
			return a, true
		}
	}
	return Action{}, false
}
