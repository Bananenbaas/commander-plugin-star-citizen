package main

import (
	"strconv"
	"strings"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/texts"
)

func slash() shape { return line(9, point{12, 10}, point{90, 88}) }

func slashed(m mark) mark { return joined(m, mark{over(6, slash())}) }

func slashedTheOtherWay(m mark) mark { return joined(m, mark{over(6, mirrored(slash()))}) }

func gearUpMark() mark {
	return mark{
		key(without(polygon(3, point{8, 45}, point{30, 24}, point{92, 24}, point{92, 58}, point{12, 58}), circle(56, 52, 15))),
		key(common(ring(56, 52, 6, 8), below(0))),
	}
}

func shieldLevelMark(top float64) mark {
	outline := polygon(3, point{50, 8}, point{84, 20}, point{84, 48}, point{78, 66}, point{66, 81}, point{50, 91},
		point{34, 81}, point{22, 66}, point{16, 48}, point{16, 20})
	return mark{key(hollow(outline, 8)), key(common(grown(outline, -13), below(top)))}
}

func spaceWalkMark() mark {
	return append(each(pose{head: point{50, 16}, torso: [2]point{{50, 36}, {50, 56}}, limbs: [][]point{
		{{47, 58}, {34, 72}, {36, 90}}, {{53, 58}, {68, 70}, {64, 88}}, {{44, 34}, {26, 40}, {16, 28}}, {{56, 34}, {74, 42}, {86, 32}}}}.mark(),
		func(s shape) shape { return turned(s, 28) }), key(circle(12, 72, 4), circle(88, 78, 4), circle(16, 10, 3)))
}

func states() []icon {
	all := joinedIcons(
		one("gear-deployed", gearMark()), one("gear-retracted", gearUpMark()),
		one("gear-deploying", withBadge(gearMark(), deployed())), one("gear-retracting", withBadge(gearMark(), retracted())),
		one("vtol-deployed", vtolMark()), one("vtol-retracted", sideMark()),
		one("vtol-deploying", withBadge(vtolMark(), deployed())), one("vtol-retracting", withBadge(vtolMark(), retracted())),
		one("transformation-deployed", wingsMark()), one("transformation-retracted", foldedWingsMark()),
		one("transformation-deploying", withBadge(wingsMark(), deployed())), one("transformation-retracting", withBadge(wingsMark(), retracted())),
		one("doors-open", doorsOpenMark()), one("doors-closed", doorsMark()),
		one("door_locks-locked", padlockMark()), one("door_locks-unlocked", openPadlockMark()),
		one("landed-landed", landedMark()), one("landed-flying", sideMark()),
		one("shields-high", shieldLevelMark(0)), one("shields-half", shieldLevelMark(48)), one("shields-low", shieldLevelMark(70)), one("shields-off", slashed(shieldLevelMark(100))),
		one("master_mode-scm", maneuverMark()), one("master_mode-nav", navigationMark()), one("master_mode-stealth", slashed(eyeMark())),
		one("operator_mode-off", slashed(modesMark())), one("operator_mode-flight", stickMark()), one("operator_mode-guns", crosshairMark()),
		one("operator_mode-turret", turretMark()), one("operator_mode-missiles", missileMark()), one("operator_mode-scanning", radarMarkWithSweep()),
		one("operator_mode-mining", miningMark()), one("operator_mode-quantum", quantumMark()), one("operator_mode-refuel", pumpMark()), one("operator_mode-salvage", salvageMark()),
		one("quantum_travel-off", slashed(quantumStatusMark())), one("quantum_travel-ready", withBadge(quantumStatusMark(), switchedOn())),
		one("quantum_travel-aligning", withBadge(quantumStatusMark(), aimed())), one("quantum_travel-traveling", quantumMark()), one("quantum_travel-cooldown", withBadge(quantumStatusMark(), timed())),
		one("movement-on_foot", walker()), one("movement-eva", spaceWalkMark()), one("movement-seated", sitMark()),
	)
	marks := map[string]mark{}
	for _, i := range icons() {
		for _, id := range i.ids {
			marks[id] = i.mark
		}
	}
	for id, v := range texts.English().Values {
		if strings.Join(v.Examples, "/") == "On/Off" {
			off := slashed
			if id == "magnified_weapon_ui" {
				off = slashedTheOtherWay
			}
			all = joinedIcons(all, one(id+"-on", marks[id]), one(id+"-off", off(marks[id])))
		}
	}
	for id, m := range warnings() {
		all = joinedIcons(all, one(id+"-none", m), one(id+"-minor", withBadge(m, cautioned())), one(id+"-major", withBadge(m, alarmed())), one(id+"-no_power", slashed(m)))
	}
	for _, id := range []string{"breathable", "g_safe_disabled_by_boost", "spacebrake_boost"} {
		all = joinedIcons(all, one(id+"-yes", marks[id]), one(id+"-no", slashed(marks[id])))
	}
	all = joinedIcons(all,
		one("boost_critical-yes", marks["boost_critical"]), one("boost_critical-no", flameMark()),
		one("armistice-yes", peaceMark()), one("armistice-no", gunZoneMark()))
	for n := 1; n <= 8; n++ {
		id := "weapon_" + strconv.Itoa(n)
		all = joinedIcons(all,
			one(id+"_in_preset-yes", withBadge(rowsMark(), numbered(n))), one(id+"_in_preset-no", withBadge(slashed(rowsMark()), numbered(n))),
			one(id+"_status-ready", withBadge(readyToFireMark(), numbered(n))), one(id+"_status-not_ready", withBadge(waitingMark(), numbered(n))),
			one(id+"_status-no_power", withBadge(slashed(boltMark()), numbered(n))))
	}
	return all
}
