package main

func shipFromTheSide() shape {
	body := polygon(3, point{94, 56}, point{64, 42}, point{40, 40}, point{16, 22}, point{20, 44}, point{8, 50}, point{8, 62}, point{62, 66})
	return without(body, polygon(1, point{60, 47}, point{76, 53}, point{60, 54}))
}

func higher(m mark, by float64) mark { return scaled(m, 1, 0, -by) }

func sideMark() mark { return mark{key(shipFromTheSide())} }

func landedMark() mark {
	return append(higher(sideMark(), 6), key(line(9, point{10, 88}, point{90, 88}), line(8, point{30, 64}, point{26, 84}), line(8, point{62, 64}, point{66, 84})))
}

func vtolMark() mark {
	return append(higher(sideMark(), 14), key(arrow(8, point{26, 60}, point{26, 94}), arrow(8, point{54, 60}, point{54, 94})))
}

func fuselage() shape {
	return polygon(2, point{50, 5}, point{57, 30}, point{58, 86}, point{50, 94}, point{42, 86}, point{43, 30})
}

func wingsMark() mark {
	wing := polygon(2, point{54, 40}, point{96, 64}, point{96, 74}, point{54, 68})
	return mark{key(fuselage(), wing, mirrored(wing))}
}

func foldedWingsMark() mark {
	wing := polygon(2, point{62, 36}, point{74, 84}, point{70, 92}, point{62, 78})
	return mark{key(fuselage()), key(wing, mirrored(wing))}
}

func frontMark() mark {
	return mark{
		key(line(10, point{50, 50}, point{8, 68}), line(10, point{50, 50}, point{92, 68}), line(8, point{50, 50}, point{26, 26}), line(8, point{50, 50}, point{74, 26})),
		over(4, circle(50, 50, 16)),
	}
}

func waves(y float64) shape {
	return union(arc(8, 20, y, 15, 9, 180, 0), arc(8, 50, y, 15, 9, 180, 360), arc(8, 80, y, 15, 9, 180, 0))
}

func seaLevelMark() mark {
	return mark{key(arrow(11, point{50, 62}, point{50, 6})), key(waves(82))}
}

func verticalSpeedMark() mark {
	return mark{key(arrow(12, point{30, 90}, point{30, 10}), arrow(12, point{70, 10}, point{70, 90}))}
}

func compassMark() mark {
	needle := polygon(1, point{69, 27}, point{58, 57}, point{31, 73}, point{42, 43})
	return mark{key(ring(50, 50, 38, 10)), key(without(needle, circle(50, 50, 5)))}
}

func weightMark() mark {
	return mark{key(without(polygon(4, point{28, 36}, point{72, 36}, point{88, 88}, point{12, 88}), arrowDown(50, 48, 80))), key(ring(50, 22, 12, 8))}
}

func arrowDown(x, from, to float64) shape { return arrow(9, point{x, from}, point{x, to}) }

func chevronsMark() mark {
	var all []shape
	for _, y := range []float64{38, 63, 88} {
		all = append(all, line(12, point{20, y}, point{50, y - 26}, point{80, y}))
	}
	return mark{key(all...)}
}

func flameMark() mark {
	return mark{key(without(dropShape(), placed(dropShape(), 0.48, 26, 41)))}
}

func thrusterMark() mark {
	return mark{
		key(polygon(3, point{34, 10}, point{66, 10}, point{80, 46}, point{20, 46})),
		key(line(10, point{30, 62}, point{28, 76}), line(10, point{50, 62}, point{50, 92}), line(10, point{70, 62}, point{72, 76})),
	}
}

func shieldSideMark(degrees float64) mark {
	turn := func(s shape) shape { return turned(s, degrees) }
	return mark{
		key(placed(shipUp(), 0.5, 27, 28)),
		key(turn(arc(14, 50, 50, 40, 40, -135, -45))),
		key(turn(arc(4, 50, 50, 40, 40, -20, 200))),
	}
}

func linkMark() mark {
	link := hollow(line(30, point{26, 74}, point{38, 62}), 9)
	other := hollow(line(30, point{62, 38}, point{74, 26}), 9)
	return mark{key(link, other), key(line(7, point{30, 22}, point{36, 34}), line(7, point{14, 36}, point{26, 40}), line(7, point{70, 78}, point{64, 66}), line(7, point{86, 64}, point{74, 60}))}
}

func bracketShape(near, far, length, width float64) shape {
	corner := func(x, y, dx, dy float64) shape {
		return line(width, point{x + dx*length, y}, point{x, y}, point{x, y + dy*length})
	}
	return union(corner(near, near, 1, 1), corner(far, near, -1, 1), corner(near, far, 1, -1), corner(far, far, -1, -1))
}

func masterModeMark() mark {
	return mark{
		key(placed(shipUp(), 0.5, 27, 28)),
		key(arc(9, 50, 50, 40, 40, -150, -20), polygon(1, point{96, 30}, point{94, 54}, point{75, 40})),
		key(arc(9, 50, 50, 40, 40, 30, 160), polygon(1, point{4, 70}, point{6, 46}, point{25, 60})),
	}
}

func maneuverMark() mark {
	return mark{
		key(placed(shipUp(), 0.62, 21.5, 22)),
		key(arrow(8, point{26, 50}, point{4, 50}), arrow(8, point{74, 50}, point{96, 50})),
		key(arrow(8, point{50, 20}, point{50, 4}), arrow(8, point{50, 80}, point{50, 96})),
	}
}

func navigationMark() mark {
	return mark{
		key(placed(shipUp(), 0.72, 17, 2)),
		key(line(8, point{50, 72}, point{50, 96}), line(8, point{28, 66}, point{28, 84}), line(8, point{72, 66}, point{72, 84})),
	}
}

func stickMark() mark {
	return mark{key(box(20, 74, 80, 92, 6)), key(line(14, point{50, 74}, point{54, 34})), key(line(24, point{54, 28}, point{55, 20})), over(3, line(7, point{66, 14}, point{74, 10}))}
}

func gaugeMark() mark { return speedMark() }

func limiterMark() mark {
	return append(gaugeMark(), over(4, line(9, point{84, 14}, point{70, 34})))
}

func proximityMark() mark {
	return mark{
		key(placed(shipUp(), 0.68, 19, 36)),
		key(line(11, point{10, 13}, point{90, 13})),
		key(line(7, point{34, 33}, point{50, 25}, point{66, 33})),
	}
}

func proximityLandingMark() mark {
	return mark{
		key(placed(shipFromTheSide(), 0.84, 8, -4)),
		key(line(11, point{10, 91}, point{90, 91})),
		key(line(7, point{34, 66}, point{50, 74}, point{66, 66})),
	}
}

func levelMark() mark {
	return mark{
		key(hollow(line(42, point{26, 50}, point{74, 50}), 9)),
		key(circle(50, 50, 8)), key(line(5, point{34, 38}, point{34, 62}), line(5, point{66, 38}, point{66, 62})),
	}
}

func ground() shape { return common(circle(50, 134, 56), above(96)) }

func gravityMark() mark { return mark{key(ground()), key(arrow(13, point{50, 12}, point{50, 70}))} }

func hoverMark() mark {
	return mark{key(ground()), key(placed(shipFromTheSide(), 0.8, 10, -8)), key(arrow(7, point{28, 74}, point{28, 52}), arrow(7, point{66, 74}, point{66, 54}))}
}

func windMark() mark {
	return mark{
		key(line(9, point{8, 34}, point{56, 34}), arc(9, 56, 22, 12, 12, -140, 90)),
		key(line(9, point{8, 52}, point{80, 52}), arc(9, 80, 40, 12, 12, -140, 90)),
		key(line(9, point{8, 70}, point{52, 70}), arc(9, 52, 82, 12, 12, -90, 140)),
	}
}

func flapMark() mark {
	return mark{
		key(polygon(4, point{8, 42}, point{30, 26}, point{62, 32}, point{62, 46}, point{10, 48})),
		over(4, line(12, point{72, 44}, point{90, 70})),
		key(arc(6, 62, 44, 36, 36, 60, 100), polygon(1, point{48, 80}, point{62, 71}, point{62, 89})),
	}
}

func brakeMark() mark {
	return mark{key(ring(50, 50, 24, 9)), key(circle(50, 50, 8)), key(arc(9, 50, 50, 42, 42, -50, 50), arc(9, 50, 50, 42, 42, 130, 230))}
}

func quantumStatusMark() mark {
	orbit := arc(7, 50, 50, 44, 17, 0, 360)
	return mark{key(orbit, turned(orbit, 60), turned(orbit, 120)), over(4, circle(50, 50, 9))}
}

func planetMark() mark {
	tilt := func(s shape) shape { return turned(s, -22) }
	return mark{key(tilt(arc(7, 50, 50, 46, 14, 0, 360))), over(4, circle(50, 50, 26)), over(4, tilt(arc(7, 50, 50, 46, 14, 8, 172)))}
}

func distanceMark() mark {
	return mark{key(circle(14, 50, 11), hollow(circle(86, 50, 12), 7)), key(line(7, point{34, 50}, point{38, 50}), line(7, point{48, 50}, point{52, 50}), line(7, point{62, 50}, point{66, 50}))}
}

func spoolMark() mark {
	blade := arc(10, 50, 30, 20, 20, -90, 60)
	return mark{key(blade, turned(blade, 120), turned(blade, 240)), over(4, circle(50, 50, 11))}
}

func calibrationMark() mark {
	return mark{key(bracketShape(12, 88, 18, 9)), key(ring(50, 50, 17, 8)), key(circle(50, 50, 5))}
}
