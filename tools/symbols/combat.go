package main

func gunMark() mark {
	return mark{
		key(box(8, 28, 52, 56, 4)), key(line(13, point{50, 40}, point{88, 40})), key(box(82, 30, 94, 50, 2)),
		over(4, polygon(3, point{22, 56}, point{42, 56}, point{52, 86}, point{12, 86})),
	}
}

func crosshairMark() mark {
	return mark{key(ring(50, 50, 29, 9)), key(circle(50, 50, 6)),
		key(line(9, point{50, 7}, point{50, 28}), line(9, point{50, 72}, point{50, 93}), line(9, point{7, 50}, point{28, 50}), line(9, point{72, 50}, point{93, 50}))}
}

func missileUpright() shape {
	return union(
		polygon(1, point{42, 40}, point{50, 6}, point{58, 40}),
		box(41, 36, 59, 72, 1),
		polygon(1, point{44, 50}, point{44, 73}, point{24, 80}, point{26, 68}),
		polygon(1, point{56, 50}, point{56, 73}, point{76, 80}, point{74, 68}))
}

func missileMark() mark {
	return each(mark{key(missileUpright()), key(line(9, point{50, 82}, point{50, 94}))}, func(s shape) shape { return turned(s, 45) })
}

func rocketMark() mark {
	return mark{key(placed(missileUpright(), 1, 0, -4)), key(line(8, point{38, 80}, point{36, 90}), line(8, point{50, 78}, point{50, 94}), line(8, point{62, 80}, point{64, 90}))}
}

func impactMark() mark { return mark{key(without(star(8, 45, 22), circle(50, 50, 9)))} }

func rowsMark() mark {
	var all []shape
	for _, y := range []float64{22, 50, 78} {
		all = append(all, circle(17, y, 9), line(12, point{38, y}, point{88, y}))
	}
	return mark{key(all...)}
}

func presetNumberMark() mark {
	return mark{key(rowsMark()[0].shape), over(6, circle(78, 78, 20)),
		{union(line(5, point{74, 66}, point{71, 90}), line(5, point{85, 66}, point{82, 90}), line(5, point{66, 73}, point{90, 73}), line(5, point{65, 84}, point{89, 84})), toneCut, 0}}
}

func flareMark() mark {
	ray := union(line(9, point{50, 30}, point{50, 18}), circle(50, 6, 5))
	var rays []shape
	for i := range 8 {
		rays = append(rays, turned(ray, float64(i)*45))
	}
	return mark{key(circle(50, 50, 12)), key(rays...)}
}

func noiseMark() mark {
	jagged := line(9, point{7, 34}, point{21, 14}, point{36, 44}, point{50, 14}, point{64, 44}, point{79, 14}, point{93, 34})
	return mark{key(jagged, placed(jagged, 1, 0, 42))}
}

func gimbalMark() mark {
	return mark{key(bracketShape(9, 91, 16, 9)), key(ring(50, 50, 20, 8)), key(line(8, point{50, 20}, point{50, 40}), line(8, point{50, 60}, point{50, 80}), line(8, point{20, 50}, point{40, 50}), line(8, point{60, 50}, point{80, 50}))}
}

func bullet(x, y float64) shape {
	return union(polygon(1, point{x - 8, y + 18}, point{x - 5, y + 6}, point{x, y - 2}, point{x + 5, y + 6}, point{x + 8, y + 18}),
		box(x-9, y+22, x+9, y+48, 1), box(x-10, y+52, x+10, y+58, 1))
}

func bulletsMark() mark { return mark{key(bullet(20, 34), bullet(50, 20), bullet(80, 6))} }

func hudMark() mark {
	return mark{key(bracketShape(9, 91, 16, 9)), key(line(8, point{24, 50}, point{38, 50}), line(8, point{62, 50}, point{76, 50}), line(8, point{38, 50}, point{50, 62}, point{62, 50})), key(line(6, point{40, 30}, point{60, 30}))}
}

func courseMark() mark {
	return mark{key(circle(14, 86, 7), circle(30, 72, 7), circle(44, 56, 7), circle(57, 41, 7)), key(polygon(2, point{92, 8}, point{84, 42}, point{58, 16}))}
}

func precisionMark() mark {
	return mark{key(line(7, point{12, 92}, point{42, 40}), line(7, point{88, 92}, point{58, 40})), key(ring(50, 22, 13, 7)), key(line(6, point{36, 76}, point{64, 76}), line(6, point{42, 58}, point{58, 58}))}
}

func pip(x, y, r float64) shape { return union(ring(x, y, r, r*0.5), circle(x, y, r*0.3)) }

func diamond(x, y, r float64) shape {
	return polygon(1, point{x, y - r}, point{x + r, y}, point{x, y + r}, point{x - r, y})
}

func lagMark() mark {
	return mark{key(pip(24, 72, 17)), key(circle(43, 55, 5), circle(54, 45, 5)), key(placed(shipUp(), 0.46, 54, 6))}
}

func onePipMark() mark { return mark{key(pip(50, 50, 32))} }

func pipGroupMark() mark {
	return mark{key(ring(50, 50, 39, 9)), key(circle(50, 32, 9), circle(33, 60, 9), circle(67, 60, 9))}
}

func pipPerWeaponMark() mark { return mark{key(pip(50, 25, 18), pip(25, 70, 18), pip(75, 70, 18))} }

func pipPerTypeMark() mark {
	return mark{key(pip(28, 50, 21)), key(hollow(diamond(74, 50, 22), 8), circle(74, 50, 6))}
}

func fadingMark() mark {
	return mark{key(ring(22, 50, 14, 12)), key(ring(56, 50, 14, 7)), key(ring(85, 50, 12, 3))}
}

func magnifierMark() mark {
	return mark{key(ring(40, 40, 28, 10)), key(line(15, point{66, 66}, point{88, 88})), key(circle(40, 40, 6), line(6, point{40, 24}, point{40, 30}), line(6, point{40, 50}, point{40, 56}), line(6, point{24, 40}, point{30, 40}), line(6, point{50, 40}, point{56, 40}))}
}

func convergenceMark() mark {
	return mark{key(line(9, point{16, 93}, point{66, 8}), line(9, point{84, 93}, point{34, 8})), over(5, circle(50, 35, 11))}
}

func turretMark() mark {
	return mark{key(line(12, point{54, 44}, point{88, 18})), over(4, common(circle(46, 66, 29), above(66))), key(box(8, 72, 84, 88, 3))}
}

func gunZoneMark() mark { return append(scaled(gunMark(), 0.7, 14, 17), key(ring(50, 50, 41, 9))) }

func readyToFireMark() mark { return mark{key(line(14, point{12, 48}, point{36, 74}, point{88, 18}))} }

func waitingMark() mark {
	return mark{
		key(line(9, point{22, 10}, point{78, 10}), line(9, point{22, 90}, point{78, 90})),
		key(polygon(3, point{30, 20}, point{70, 20}, point{52, 50}, point{70, 80}, point{30, 80}, point{48, 50})),
	}
}

func burstMark() mark {
	return mark{key(without(star(10, 45, 29), union(line(9, point{50, 32}, point{50, 52}), circle(50, 66, 5.5))))}
}

func ejectMark() mark {
	return mark{
		key(line(14, point{20, 24}, point{27, 58}), line(14, point{29, 62}, point{58, 62})),
		key(line(8, point{29, 76}, point{26, 92}), line(8, point{43, 76}, point{43, 95}), line(8, point{57, 76}, point{60, 92})),
		key(arrow(13, point{80, 74}, point{80, 6})),
	}
}

func exitMark() mark {
	return mark{
		key(line(9, point{62, 26}, point{62, 8}, point{92, 8}, point{92, 92}, point{62, 92}, point{62, 76})),
		key(scaled(runner(), 0.8, -8, 9)[0].shape),
	}
}

func jettisonMark() mark {
	return mark{key(placed(crate(), 0.58, 4, 38)), key(line(7, point{12, 28}, point{12, 14}), line(7, point{33, 28}, point{33, 14}), line(7, point{54, 28}, point{54, 14})), key(arrow(12, point{66, 40}, point{94, 12}))}
}
