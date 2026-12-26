package main

func boltMark() mark {
	return mark{key(polygon(1, point{60, 5}, point{24, 56}, point{47, 56}, point{40, 95}, point{76, 40}, point{54, 40}))}
}

func powerMark() mark {
	return mark{key(arc(11, 50, 55, 34, 34, -55, 235)), key(line(11, point{50, 11}, point{50, 48}))}
}

func snowflakeMark() mark {
	arm := union(line(8, point{50, 50}, point{50, 8}), line(7, point{36, 14}, point{50, 28}, point{64, 14}))
	var arms []shape
	for i := range 6 {
		arms = append(arms, turned(arm, float64(i)*60))
	}
	return mark{key(arms...)}
}

func radarMark() mark {
	return mark{key(ring(50, 50, 39, 9)), key(ring(50, 50, 19, 6)), over(4, line(8, point{50, 50}, point{76, 24})), key(circle(30, 34, 6), circle(62, 70, 5))}
}

func chipMark() mark {
	var pins []shape
	for _, at := range []float64{36, 50, 64} {
		pins = append(pins, line(6, point{at, 9}, point{at, 91}), line(6, point{9, at}, point{91, at}))
	}
	return mark{key(pins...), over(0, box(22, 22, 78, 78, 6)), {hollow(box(35, 35, 65, 65, 3), 5), toneCut, 0}}
}

func serverMark() mark {
	unit := without(box(10, 14, 90, 44, 5), union(circle(24, 29, 5), line(6, point{48, 29}, point{76, 29})))
	return mark{key(unit), key(placed(unit, 1, 0, 40))}
}

func screenShape() shape {
	return union(hollow(box(7, 12, 93, 72, 6), 9), line(9, point{34, 87}, point{66, 87}), line(9, point{50, 72}, point{50, 87}))
}

func graphScreenMark() mark {
	return mark{key(screenShape()), key(line(7, point{24, 54}, point{38, 38}, point{54, 50}, point{76, 28}))}
}

func filmMark() mark {
	return mark{key(without(box(8, 16, 92, 84, 5), union(line(7, point{20, 28}, point{20, 30}), line(7, point{20, 49}, point{20, 51}), line(7, point{20, 70}, point{20, 72}),
		line(7, point{80, 28}, point{80, 30}), line(7, point{80, 49}, point{80, 51}), line(7, point{80, 70}, point{80, 72}), box(32, 26, 68, 74, 2))))}
}

func cubeMark() mark {
	return mark{key(without(hexagon(50, 50, 42), line(6, point{50, 92}, point{50, 50}, point{14, 29}))), {line(6, point{50, 50}, point{86, 29}), toneCut, 0}}
}

func graphicsCardMark() mark {
	return mark{key(without(box(14, 24, 94, 72, 5), union(ring(38, 48, 14, 5), ring(72, 48, 14, 5)))), key(line(8, point{7, 16}, point{7, 88})), key(line(8, point{26, 80}, point{58, 80}))}
}

func memoryMark() mark {
	return mark{
		key(without(box(6, 26, 94, 64, 4), union(box(16, 36, 32, 54, 1), box(42, 36, 58, 54, 1), box(68, 36, 84, 54, 1)))),
		key(line(7, point{16, 74}, point{16, 78}), line(7, point{30, 74}, point{30, 78}), line(7, point{44, 74}, point{44, 78}), line(7, point{58, 74}, point{58, 78}), line(7, point{72, 74}, point{72, 78}), line(7, point{84, 74}, point{84, 78})),
	}
}

func roundTripMark() mark {
	return mark{key(arrow(11, point{10, 34}, point{92, 34})), key(arrow(11, point{90, 66}, point{8, 66}))}
}

func tray() shape { return line(10, point{12, 62}, point{12, 90}, point{88, 90}, point{88, 62}) }

func downloadMark() mark { return mark{key(tray()), key(arrow(13, point{50, 8}, point{50, 74}))} }

func uploadMark() mark { return mark{key(tray()), key(arrow(13, point{50, 72}, point{50, 6}))} }

func shardMark() mark {
	return mark{key(hexagon(50, 27, 22), hexagon(28, 66, 22), hexagon(72, 66, 22))}
}

func crate() shape {
	return union(hollow(box(10, 10, 90, 90, 4), 11), line(10, point{20, 20}, point{80, 80}))
}

func crateMark() mark { return mark{key(crate())} }

func padlockBody() shape {
	return without(box(20, 44, 80, 92, 7), union(circle(50, 63, 7), line(7, point{50, 64}, point{50, 77})))
}

func padlockMark() mark { return mark{key(padlockBody()), key(arc(10, 50, 44, 20, 30, 180, 360))} }

func openPadlockMark() mark {
	return mark{key(padlockBody()), key(line(10, point{30, 46}, point{30, 30}), arc(10, 50, 30, 20, 22, 180, 345))}
}

func portMark(lock mark) mark {
	return joined(mark{key(hollow(hexagon(50, 50, 45), 9))}, scaled(lock, 0.5, 25, 24))
}

func doorPanels() shape { return union(box(7, 10, 28, 90, 4), box(72, 10, 93, 90, 4)) }

func doorsMark() mark {
	return mark{key(without(union(box(8, 10, 46, 90, 4), box(54, 10, 92, 90, 4)), union(line(7, point{36, 44}, point{36, 56}), line(7, point{64, 44}, point{64, 56}))))}
}

func doorsOpenMark() mark {
	return mark{key(doorPanels()), key(polygon(2, point{34, 50}, point{46, 38}, point{46, 62}), polygon(2, point{66, 50}, point{54, 38}, point{54, 62}))}
}

func doorsCloseMark() mark {
	return mark{key(doorPanels()), key(polygon(2, point{47, 50}, point{35, 38}, point{35, 62}), polygon(2, point{53, 50}, point{65, 38}, point{65, 62}))}
}

func eyeMark() mark {
	lens := common(circle(50, 80, 54), circle(50, 20, 54))
	return mark{key(hollow(lens, 9)), key(without(circle(50, 50, 14), circle(58, 44, 11)))}
}

func pumpMark() mark {
	return mark{key(without(box(12, 12, 56, 78, 5), box(22, 22, 46, 40, 2))), key(line(9, point{8, 88}, point{60, 88})),
		key(line(8, point{58, 50}, point{70, 54}, point{70, 74}, point{84, 74}, point{84, 36}, point{70, 20}))}
}

func modesMark() mark {
	return mark{key(box(10, 10, 45, 45, 6), box(55, 10, 90, 45, 6), box(10, 55, 45, 90, 6)), key(hollow(box(55, 55, 90, 90, 6), 8))}
}

func seatMark() mark {
	return mark{key(box(30, 8, 70, 64, 11)), key(box(12, 48, 24, 82, 5), box(76, 48, 88, 82, 5)), key(box(28, 70, 72, 90, 5))}
}

func flagMark() mark {
	return mark{key(line(9, point{20, 8}, point{20, 94})), key(polygon(3, point{30, 14}, point{88, 14}, point{72, 35}, point{88, 56}, point{30, 56}))}
}

func pinShape() shape {
	return without(union(circle(50, 37, 29), polygon(1, point{26.3, 51.3}, point{73.7, 51.3}, point{50, 92})), circle(50, 37, 12))
}

func pinMark() mark { return mark{key(pinShape())} }

func routeMark() mark {
	return mark{key(placed(pinShape(), 0.72, 34, 0)), key(circle(14, 88, 8), circle(33, 88, 6), circle(50, 84, 6), circle(22, 68, 5))}
}

func systemMark() mark {
	return mark{key(circle(50, 50, 12)), key(ring(50, 50, 25, 5), ring(50, 50, 41, 5)), over(4, circle(68, 32, 8)), over(4, circle(20, 78, 9))}
}

func peaceMark() mark {
	gun := scaled(gunMark(), 0.7, 14, 17)
	return append(gun, key(ring(50, 50, 41, 9)), over(5, line(9, point{21, 21}, point{79, 79})))
}

func cuffsMark() mark {
	return mark{key(ring(26, 62, 18, 10), ring(74, 62, 18, 10)), key(ring(42, 26, 8, 6), ring(58, 26, 8, 6)), key(line(7, point{32, 42}, point{37, 34}), line(7, point{68, 42}, point{63, 34}))}
}

func scalesMark() mark {
	pan := union(line(5, point{22, 26}, point{8, 58}), line(5, point{22, 26}, point{36, 58}), common(circle(22, 56, 17), below(58)))
	return mark{key(line(8, point{50, 12}, point{50, 88}), line(8, point{20, 24}, point{80, 24}), line(9, point{30, 90}, point{70, 90})), key(pan, mirrored(pan))}
}

func leafMark() mark {
	leaf := common(circle(28, 34, 58), circle(72, 66, 58))
	return mark{key(without(turned(leaf, 90), line(6, point{24, 76}, point{66, 34}))), key(line(8, point{10, 90}, point{26, 74}))}
}

func thermometerMark() mark {
	tube := union(line(26, point{40, 20}, point{40, 62}), circle(40, 74, 21))
	return mark{key(without(tube, line(10, point{40, 20}, point{40, 46}))), key(line(7, point{66, 20}, point{82, 20}), line(7, point{66, 36}, point{76, 36}), line(7, point{66, 52}, point{82, 52}))}
}

func pressureMark() mark {
	return mark{key(line(10, point{12, 50}, point{88, 50})), key(arrow(12, point{50, 10}, point{50, 42}), arrow(12, point{50, 90}, point{50, 58}))}
}

func densityMark() mark {
	return mark{key(circle(22, 24, 10), circle(54, 16, 7), circle(82, 30, 10), circle(40, 46, 9), circle(68, 56, 11), circle(16, 62, 8), circle(38, 78, 11), circle(66, 86, 8), circle(88, 78, 7))}
}

func radiationMark() mark {
	blade := common(without(circle(50, 50, 44), circle(50, 50, 17)), polygon(0, point{50, 50}, point{16, -9}, point{84, -9}))
	return mark{key(circle(50, 50, 10)), key(blade, turned(blade, 120), turned(blade, 240))}
}

func coinMark() mark {
	return mark{key(without(circle(50, 50, 43), union(ring(50, 50, 32, 5), diamond(50, 50, 16))))}
}

func targetMark() mark {
	return mark{key(ring(50, 50, 38, 10)), key(ring(50, 50, 20, 8)), key(circle(50, 50, 7))}
}

func checklistMark() mark {
	var all []shape
	for _, y := range []float64{22, 50, 78} {
		all = append(all, line(8, point{9, y}, point{17, y + 8}, point{31, y - 9}), line(11, point{46, y}, point{90, y}))
	}
	return mark{key(all...)}
}

func documentMark() mark {
	return mark{
		key(without(box(17, 14, 83, 94, 6), union(line(7, point{32, 42}, point{68, 42}), line(7, point{32, 58}, point{68, 58}), line(7, point{32, 74}, point{54, 74})))),
		over(4, box(36, 5, 64, 24, 4)),
	}
}

func plusMark() mark { return mark{key(box(36, 9, 64, 91, 5), box(9, 36, 91, 64, 5))} }

func foodMark() mark {
	return mark{key(line(6, point{20, 10}, point{20, 34}), line(6, point{32, 10}, point{32, 34}), line(6, point{44, 10}, point{44, 34}), arc(7, 32, 34, 12, 12, 0, 180), line(10, point{32, 46}, point{32, 90})),
		key(union(line(10, point{72, 50}, point{72, 90}), polygon(3, point{68, 10}, point{82, 20}, point{82, 54}, point{68, 54})))}
}

func glassMark() mark {
	cup := polygon(4, point{20, 12}, point{80, 12}, point{72, 88}, point{28, 88})
	return mark{key(hollow(cup, 9)), key(common(grown(cup, -14), below(44)))}
}

func moleculeMark() mark {
	return mark{key(ring(25, 50, 16, 12), ring(75, 50, 16, 12)), key(line(6, point{47, 43}, point{53, 43}), line(6, point{47, 57}, point{53, 57}))}
}

func heartShape() shape {
	return union(circle(31, 35, 22), circle(69, 35, 22), polygon(1, point{14, 48}, point{50, 34}, point{86, 48}, point{50, 88}))
}

func heartbeatMark() mark {
	return mark{key(without(heartShape(), line(6.5, point{0, 50}, point{32, 50}, point{41, 34}, point{53, 66}, point{62, 50}, point{100, 50})))}
}

func cocktailMark() mark {
	bowl := polygon(2, point{12, 14}, point{88, 14}, point{50, 58})
	return mark{key(without(bowl, polygon(0, point{28, 20}, point{72, 20}, point{64, 30}, point{36, 30}))), key(line(8, point{50, 56}, point{50, 88}), line(9, point{28, 90}, point{72, 90}))}
}

func cardMark() mark {
	return mark{key(without(box(6, 18, 94, 82, 7), union(circle(30, 41, 9), common(circle(30, 74, 17), above(70)), line(6, point{56, 38}, point{80, 38}), line(6, point{56, 52}, point{80, 52}), line(6, point{56, 66}, point{70, 66}))))}
}

func gamepadMark() mark {
	body := union(box(12, 28, 88, 66, 16), circle(22, 66, 16), circle(78, 66, 16))
	return mark{key(without(body, union(line(7, point{20, 47}, point{38, 47}), line(7, point{29, 38}, point{29, 56}), circle(66, 52, 5), circle(76, 41, 5))))}
}

func pauseMark() mark { return mark{key(box(20, 14, 42, 86, 4), box(58, 14, 80, 86, 4))} }

func calendarMark() mark {
	return mark{key(without(box(10, 16, 90, 92, 6), union(line(5, point{10, 38}, point{90, 38}), circle(30, 54, 5), circle(50, 54, 5), circle(70, 54, 5), circle(30, 74, 5), circle(50, 74, 5)))),
		over(3, line(8, point{30, 10}, point{30, 24}), line(8, point{70, 10}, point{70, 24}))}
}

func pitchMark() mark {
	return mark{key(shipTilt(0)), key(arc(8, 50, 50, 42, 42, -60, 60), arrowHead(71, 86, 150))}
}

func shipTilt(degrees float64) shape { return turned(placed(shipFromTheSide(), 0.68, 8, 20), degrees) }

func arrowHead(x, y, degrees float64) shape {
	return placed(turned(polygon(1, point{50, 38}, point{62, 60}, point{38, 60}), degrees), 1, x-50, y-50)
}

func rollMark() mark {
	return mark{key(scaled(frontMark(), 0.56, 22, 24)[0].shape), over(3, circle(50, 52, 9)), key(arc(8, 50, 52, 42, 42, -150, -20), arrowHead(90, 42, 160))}
}

func yawMark() mark {
	return mark{key(placed(shipUp(), 0.7, 18, 26)), key(arc(8, 50, 60, 42, 46, -150, -40), arrowHead(86, 36, 130))}
}

func lateralMark() mark {
	return mark{key(placed(shipUp(), 0.52, 26, 26)), key(arrow(9, point{26, 50}, point{3, 50}), arrow(9, point{74, 50}, point{97, 50}))}
}

func longitudinalMark() mark {
	return mark{key(placed(shipUp(), 0.52, 26, 28)), key(arrow(9, point{50, 27}, point{50, 6}), arrow(9, point{50, 75}, point{50, 96}))}
}

func verticalMark() mark {
	return mark{key(placed(shipFromTheSide(), 0.6, 20, 23)), key(arrow(9, point{50, 34}, point{50, 8}), arrow(9, point{50, 70}, point{50, 96}))}
}

func shakes() part {
	return key(line(7, point{8, 20}, point{16, 32}, point{8, 44}, point{16, 56}), line(7, point{92, 20}, point{84, 32}, point{92, 44}, point{84, 56}))
}

func recoilMark() mark {
	return append(scaled(gunMark(), 0.8, 18, 18), key(arrow(9, point{66, 14}, point{26, 14})))
}

func shakerMark() mark { return append(scaled(stickMark(), 0.86, 6, 8), shakes()) }

func towerMark() mark {
	return mark{key(line(7, point{50, 4}, point{50, 16})), key(without(polygon(3, point{28, 18}, point{72, 18}, point{82, 44}, point{18, 44}), line(6, point{32, 31}, point{68, 31}))), over(3, polygon(2, point{38, 50}, point{62, 50}, point{70, 93}, point{30, 93}))}
}

func dockingMark() mark {
	return mark{
		key(box(6, 30, 32, 70, 4), box(30, 40, 50, 60, 2)),
		key(without(box(56, 20, 94, 80, 5), box(50, 38, 74, 62, 2))),
	}
}

func callMark() mark {
	return mark{key(circle(18, 82, 11)), key(arc(10, 18, 82, 32, 32, -90, 0), arc(10, 18, 82, 52, 52, -90, 0), arc(10, 18, 82, 72, 72, -90, 0))}
}

func pingMark() mark {
	side := union(arc(8, 50, 50, 24, 24, -45, 45), arc(8, 50, 50, 42, 42, -45, 45))
	return mark{key(circle(50, 50, 10)), key(side, mirrored(side))}
}

func coneMark() mark {
	return mark{key(circle(14, 50, 9)), key(line(8, point{26, 42}, point{78, 14}), line(8, point{26, 58}, point{78, 86})), key(arc(8, 14, 50, 74, 74, -24, 24))}
}

func beamMark() mark {
	return mark{key(polygon(3, point{8, 32}, point{34, 38}, point{34, 62}, point{8, 68})), key(line(9, point{42, 50}, point{70, 50})), key(turned(placed(star(6, 26, 11), 1, 28, 0), 0))}
}

func beamPowerMark() mark {
	return mark{key(line(18, point{14, 28}, point{86, 28})), key(line(5, point{8, 66}, point{92, 66}))}
}

func canisterMark() mark {
	return mark{key(without(box(24, 18, 76, 92, 8), union(line(6, point{24, 38}, point{76, 38}), line(6, point{24, 74}, point{76, 74})))), key(line(10, point{40, 10}, point{60, 10}))}
}

func headsMark(left, right bool) mark {
	head := polygon(2, point{12, 8}, point{40, 8}, point{33, 28}, point{19, 28})
	beam := line(9, point{26, 40}, point{26, 70})
	m := mark{key(line(12, point{10, 88}, point{90, 88}))}
	for _, side := range []struct {
		on     bool
		change func(shape) shape
	}{{left, func(s shape) shape { return s }}, {right, mirrored}} {
		if side.on {
			m = append(m, key(side.change(head), side.change(beam)))
		} else {
			m = append(m, key(side.change(hollow(head, 6))))
		}
	}
	return m
}

func crackedMark() mark {
	return mark{key(without(box(9, 14, 91, 86, 5), line(8, point{60, 6}, point{42, 34}, point{60, 50}, point{38, 68}, point{48, 94})))}
}

func dissolvingMark() mark {
	return mark{key(box(8, 14, 42, 86, 4)), key(box(48, 18, 60, 30, 1), box(48, 44, 62, 58, 1), box(48, 70, 60, 82, 1), box(68, 30, 78, 40, 1), box(70, 60, 79, 69, 1), box(85, 46, 92, 53, 1), box(84, 18, 90, 24, 1), box(85, 78, 91, 84, 1))}
}

func spacingMark() mark {
	return mark{key(line(10, point{36, 10}, point{36, 90}), line(10, point{64, 10}, point{64, 90})), key(arrow(8, point{24, 50}, point{3, 50}), arrow(8, point{76, 50}, point{97, 50}))}
}

func beamAxisMark() mark {
	return mark{key(line(10, point{16, 10}, point{16, 60}), line(10, point{38, 10}, point{38, 60})), key(line(10, point{48, 72}, point{92, 72}), line(10, point{48, 90}, point{92, 90})), key(arc(8, 50, 60, 32, 36, -75, -8), arrowHead(82, 52, 180))}
}

func tractorMark() mark {
	return mark{key(polygon(3, point{6, 38}, point{20, 32}, point{20, 68}, point{6, 62})), key(line(7, point{30, 40}, point{52, 30}), line(7, point{30, 60}, point{52, 70}), line(7, point{30, 50}, point{50, 50})), key(placed(crate(), 0.36, 58, 32))}
}

func wristMark() mark {
	return mark{key(polygon(3, point{34, 18}, point{38, 5}, point{62, 5}, point{66, 18}), polygon(3, point{34, 82}, point{38, 95}, point{62, 95}, point{66, 82})),
		key(hollow(box(20, 22, 80, 78, 10), 9)), key(line(7, point{38, 42}, point{62, 42}), line(7, point{38, 58}, point{54, 58}))}
}

func mapMark() mark {
	return mark{key(line(6, point{16, 74}, point{38, 30}, point{62, 60}, point{86, 20}), line(6, point{62, 60}, point{82, 84})), over(3, circle(16, 74, 10), circle(38, 30, 9), circle(62, 60, 12), circle(86, 20, 9), circle(82, 84, 8))}
}

func backpackMark() mark {
	return mark{key(arc(8, 50, 24, 15, 15, 180, 360)), key(without(box(18, 24, 82, 93, 14), union(hollow(box(32, 56, 68, 82, 4), 5), line(5, point{34, 42}, point{66, 42}))))}
}

func torchMark() mark {
	return mark{key(box(5, 40, 42, 60, 4)), key(polygon(3, point{47, 40}, point{62, 28}, point{62, 72}, point{47, 60})), key(line(8, point{74, 50}, point{94, 50}), line(8, point{73, 33}, point{90, 22}), line(8, point{73, 67}, point{90, 78}))}
}

func helmetShape() shape {
	return without(union(circle(50, 47, 40), box(22, 54, 78, 92, 10)), line(28, point{46, 48}, point{74, 48}))
}

func helmetMark() mark { return mark{key(helmetShape())} }

func wipeMark() mark {
	return mark{key(hollow(line(56, point{34, 58}, point{66, 58}), 9)), key(line(8, point{50, 80}, point{66, 44})), key(arc(6, 50, 80, 38, 38, -125, -80)), key(line(7, point{20, 14}, point{20, 22}), line(7, point{50, 8}, point{50, 18}), line(7, point{80, 14}, point{80, 22}))}
}

func micMark() mark {
	return mark{key(line(26, point{50, 22}, point{50, 44})), key(arc(8, 50, 44, 26, 26, 0, 180)), key(line(8, point{50, 70}, point{50, 88}), line(8, point{34, 90}, point{66, 90}))}
}

func nearbyMicMark() mark {
	return append(scaled(micMark(), 0.8, 10, 10), key(arc(7, 50, 38, 46, 46, -40, 25), arc(7, 50, 38, 46, 46, 155, 220)))
}

func speakerMark() mark {
	return mark{key(polygon(3, point{8, 38}, point{24, 38}, point{46, 18}, point{46, 82}, point{24, 62}, point{8, 62})), key(arc(9, 46, 50, 20, 20, -50, 50), arc(9, 46, 50, 40, 40, -50, 50))}
}

func cameraMark() mark {
	return mark{key(without(union(box(7, 28, 93, 86, 8), polygon(3, point{34, 30}, point{40, 15}, point{60, 15}, point{66, 30})), ring(50, 57, 19, 7)))}
}

func headsetMark() mark {
	return mark{key(without(box(16, 30, 84, 76, 12), polygon(2, point{42, 78}, point{50, 60}, point{58, 78}))), key(line(9, point{7, 44}, point{7, 60}), line(9, point{93, 44}, point{93, 60})), key(arc(8, 50, 34, 38, 24, 200, 340))}
}

func theaterMark() mark {
	return mark{key(hollow(box(7, 10, 93, 62, 5), 9)), key(polygon(2, point{44, 26}, point{60, 36}, point{44, 46})), key(circle(22, 80, 9), circle(50, 80, 9), circle(78, 80, 9)), key(line(9, point{10, 95}, point{90, 95}))}
}

func factoryMark() mark {
	return mark{key(without(polygon(2, point{8, 90}, point{8, 48}, point{32, 32}, point{32, 48}, point{56, 32}, point{56, 48}, point{66, 42}, point{70, 10}, point{84, 10}, point{92, 48}, point{92, 90}), union(box(20, 62, 32, 74, 0), box(44, 62, 56, 74, 0), box(68, 62, 80, 74, 0))))}
}

func vehicleMark() mark {
	return mark{key(polygon(4, point{8, 62}, point{12, 42}, point{32, 38}, point{42, 20}, point{70, 20}, point{80, 40}, point{92, 46}, point{92, 62})), over(5, circle(28, 70, 17), circle(74, 70, 17)), {union(circle(28, 70, 6), circle(74, 70, 6), polygon(1, point{46, 28}, point{66, 28}, point{71, 40}, point{40, 40})), toneCut, 0}}
}

func lungsMark() mark {
	lung := polygon(8, point{38, 34}, point{40, 78}, point{16, 84}, point{16, 58})
	return mark{key(lung, mirrored(lung)), over(4, line(8, point{50, 8}, point{50, 40}), line(7, point{40, 50}, point{50, 40}, point{60, 50}))}
}

func emitterMark() mark {
	return append(scaled(shieldMark(), 0.7, 15, 15), key(arc(7, 50, 50, 45, 45, -40, 40), arc(7, 50, 50, 45, 45, 140, 220)))
}

func radarMarkWithSweep() mark {
	sweep := common(circle(50, 50, 32), polygon(0, point{50, 50}, point{50, -10}, point{110, 20}))
	return mark{key(ring(50, 50, 39, 9)), key(sweep), key(circle(32, 58, 6), circle(56, 70, 5))}
}

func heartlineMark() mark {
	return mark{key(line(10, point{4, 50}, point{26, 50}, point{38, 18}, point{54, 78}, point{66, 50}, point{94, 50}))}
}
