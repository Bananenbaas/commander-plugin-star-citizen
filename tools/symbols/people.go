package main

func personMark() mark {
	return mark{key(circle(50, 28, 20)), key(common(circle(50, 94, 40), above(92)))}
}

func headTrackingMark() mark {
	return mark{key(circle(50, 36, 19)), key(common(circle(50, 96, 34), above(92))), key(arrow(9, point{24, 36}, point{3, 36}), arrow(9, point{76, 36}, point{97, 36}))}
}

type pose struct {
	head          point
	torso         [2]point
	limbs         [][]point
	limbThickness float64
}

func (p pose) mark() mark {
	shapes := []shape{circle(p.head.x, p.head.y, 11), line(16, p.torso[0], p.torso[1])}
	for _, limb := range p.limbs {
		shapes = append(shapes, line(9, limb...))
	}
	return mark{key(shapes...)}
}

func runner() mark {
	return pose{head: point{62, 15}, torso: [2]point{{56, 34}, {48, 54}}, limbs: [][]point{
		{{48, 56}, {66, 68}, {62, 91}}, {{48, 56}, {36, 74}, {14, 78}}, {{56, 32}, {74, 46}, {88, 38}}, {{54, 32}, {34, 34}, {26, 50}}}}.mark()
}

func walker() mark {
	return pose{head: point{52, 14}, torso: [2]point{{50, 34}, {49, 54}}, limbs: [][]point{
		{{49, 56}, {60, 72}, {64, 92}}, {{49, 56}, {42, 74}, {28, 90}}, {{52, 32}, {66, 46}, {76, 54}}, {{49, 32}, {34, 44}, {28, 58}}}}.mark()
}

func standing(arms ...[]point) mark {
	limbs := append([][]point{{{46, 58}, {44, 92}}, {{54, 58}, {56, 92}}}, arms...)
	return pose{head: point{50, 14}, torso: [2]point{{50, 34}, {50, 56}}, limbs: limbs}.mark()
}

func greetMark() mark {
	return append(standing([]point{{44, 32}, {30, 44}, {28, 60}}, []point{{56, 32}, {70, 30}, {76, 14}}), key(arc(5, 70, 24, 22, 22, -35, 25)))
}
func saluteMark() mark {
	return standing([]point{{44, 32}, {34, 46}, {34, 62}}, []point{{56, 32}, {80, 32}, {63, 11}})
}
func cheerMark() mark {
	return standing([]point{{44, 34}, {26, 26}, {20, 6}}, []point{{56, 34}, {74, 26}, {80, 6}})
}
func attentionMark() mark {
	return standing([]point{{42, 32}, {35, 46}, {35, 62}}, []point{{58, 32}, {65, 46}, {65, 62}})
}
func atEaseMark() mark {
	return pose{head: point{50, 14}, torso: [2]point{{50, 34}, {50, 54}}, limbs: [][]point{
		{{46, 56}, {30, 92}}, {{54, 56}, {70, 92}}, {{43, 32}, {26, 46}, {42, 58}}, {{57, 32}, {74, 46}, {58, 58}}}}.mark()
}
func danceMark() mark {
	return append(pose{head: point{40, 15}, torso: [2]point{{44, 34}, {52, 54}}, limbs: [][]point{
		{{52, 56}, {40, 72}, {48, 92}}, {{54, 56}, {70, 70}, {84, 84}}, {{42, 32}, {22, 38}, {12, 22}}, {{47, 32}, {64, 34}, {74, 48}}}}.mark(),
		scaled(noteMark(), 0.34, 64, 2)...)
}
func bowMark() mark {
	return pose{head: point{18, 42}, torso: [2]point{{36, 32}, {62, 40}}, limbs: [][]point{
		{{64, 42}, {62, 68}, {62, 92}}, {{66, 42}, {74, 68}, {76, 92}}, {{38, 34}, {40, 56}, {54, 60}}}}.mark()
}
func sitMark() mark {
	return append(pose{head: point{38, 15}, torso: [2]point{{38, 36}, {40, 60}}, limbs: [][]point{
		{{42, 64}, {68, 62}, {70, 90}}, {{40, 36}, {54, 50}, {66, 48}}}}.mark(), key(line(8, point{20, 34}, point{22, 74}, point{52, 76}), line(8, point{24, 76}, point{24, 93})))
}
func kickMark() mark {
	return append(pose{head: point{34, 15}, torso: [2]point{{36, 34}, {38, 56}}, limbs: [][]point{
		{{37, 58}, {30, 92}}, {{41, 58}, {58, 68}, {70, 84}}, {{33, 34}, {20, 46}, {14, 60}}, {{40, 34}, {54, 44}, {60, 34}}}}.mark(), key(circle(82, 76, 5), circle(92, 66, 4), circle(90, 86, 4), circle(78, 62, 3.5)))
}
func comeMark() mark {
	return append(scaled(standing([]point{{44, 32}, {34, 46}, {34, 62}}, []point{{56, 32}, {70, 40}, {64, 22}}), 1, -18, 0), key(arrow(10, point{94, 62}, point{60, 62})))
}

func handShape() shape {
	return union(circle(52, 64, 22), line(11, point{39, 56}, point{29, 28}), line(11, point{49, 50}, point{45, 16}), line(11, point{60, 50}, point{63, 18}),
		line(11, point{69, 58}, point{79, 32}), line(12, point{40, 74}, point{17, 58}))
}

func waveMark() mark {
	return mark{key(handShape()), key(arc(6, 60, 60, 34, 34, 25, 70), arc(6, 40, 66, 34, 30, 120, 160))}
}

func stopMark() mark {
	return mark{key(union(box(28, 48, 74, 92, 14), line(11, point{34, 54}, point{34, 24}), line(11, point{45, 54}, point{45, 13}), line(11, point{57, 54}, point{57, 13}), line(11, point{68, 54}, point{68, 24}), line(12, point{70, 74}, point{90, 52})))}
}

func thumbMark() mark {
	return mark{key(box(9, 44, 27, 90, 4)), key(box(33, 44, 86, 90, 10), polygon(6, point{44, 50}, point{54, 16}, point{62, 18}, point{62, 50}))}
}

func thumbDownMark() mark { return each(thumbMark(), flipped) }

func fist() shape {
	return without(box(26, 24, 84, 74, 12), union(line(5, point{41, 20}, point{41, 48}), line(5, point{55, 20}, point{55, 48}), line(5, point{69, 20}, point{69, 48})))
}

func fistMark() mark {
	return mark{key(fist(), box(36, 78, 74, 94, 3)), key(line(7, point{12, 22}, point{6, 14}), line(7, point{14, 40}, point{4, 38}), line(7, point{14, 58}, point{6, 64}))}
}

func pointingMark() mark {
	return mark{key(box(20, 38, 58, 80, 10), line(13, point{48, 45}, point{92, 45}), line(12, point{34, 42}, point{48, 22})), key(box(5, 40, 15, 78, 3))}
}

func rudeMark() mark {
	return mark{key(box(24, 50, 78, 90, 11), line(14, point{51, 56}, point{51, 12}), line(13, point{34, 54}, point{34, 46}), line(13, point{68, 54}, point{68, 46}), line(12, point{26, 74}, point{14, 60}))}
}

func clapMark() mark {
	palm := union(line(26, point{38, 78}, point{44, 58}), line(9, point{35, 56}, point{41, 32}), line(9, point{44, 54}, point{50, 32}))
	return mark{key(placed(palm, 1, -6, 6)), over(4, mirrored(placed(palm, 1, -6, 6))), key(line(7, point{50, 6}, point{50, 18}), line(7, point{26, 12}, point{32, 22}), line(7, point{74, 12}, point{68, 22}))}
}

func flexMark() mark {
	return mark{key(line(17, point{10, 82}, point{74, 80}), line(16, point{76, 78}, point{66, 34}), circle(60, 25, 13), common(circle(42, 74, 22), above(82)))}
}

func face(features ...shape) mark { return mark{key(without(circle(50, 50, 43), union(features...)))} }

func eyes(shapeAt func(x, y float64) shape) shape { return union(shapeAt(34, 40), shapeAt(66, 40)) }

func roundEye(x, y float64) shape { return circle(x, y, 6) }
func wideEye(x, y float64) shape  { return circle(x, y, 9) }
func closedEye(x, y float64) shape {
	return line(6, point{x - 8, y + 3}, point{x, y - 5}, point{x + 8, y + 3})
}
func flatEye(x, y float64) shape { return line(6, point{x - 8, y}, point{x + 8, y}) }

func laughMark() mark {
	return face(eyes(closedEye), common(circle(50, 56, 24), below(56)))
}
func gloatMark() mark {
	return face(eyes(flatEye), line(6, point{38, 68}, point{56, 68}, point{70, 58}), line(5, point{58, 27}, point{74, 23}))
}
func tauntMark() mark {
	return face(eyes(roundEye), line(6, point{30, 60}, point{70, 60}), line(15, point{54, 66}, point{54, 74}))
}
func angryMark() mark {
	return face(eyes(roundEye), line(6, point{24, 26}, point{42, 34}), line(6, point{76, 26}, point{58, 34}), arc(6, 50, 78, 18, 14, 200, 340))
}
func cryMark() mark {
	return face(eyes(closedEye), arc(6, 50, 80, 16, 12, 200, 340), line(8, point{32, 54}, point{32, 68}), line(8, point{68, 54}, point{68, 68}))
}
func boredMark() mark { return face(eyes(flatEye), line(6, point{34, 68}, point{66, 68})) }
func gaspMark() mark  { return face(eyes(wideEye), circle(50, 70, 11)) }
func flirtMark() mark {
	heart := placed(heartShape(), 0.3, 51, 25)
	return face(closedEye(32, 40), heart, arc(6, 50, 56, 20, 16, 15, 165))
}
func smellMark() mark {
	return append(scaled(face(eyes(closedEye), line(6, point{50, 46}, point{44, 62}, point{54, 62}), line(6, point{40, 76}, point{60, 76})), 0.78, 0, 20),
		key(line(6, point{74, 34}, point{80, 26}, point{74, 18}, point{80, 8}), line(6, point{89, 36}, point{95, 28}, point{89, 20}, point{95, 10})))
}
func burpMark() mark {
	return append(scaled(face(eyes(closedEye), circle(60, 68, 10)), 0.8, 0, 18), key(circle(80, 60, 7), circle(91, 42, 6), circle(80, 26, 5), circle(92, 14, 4)))
}
func whistleMark() mark {
	return append(scaled(face(eyes(closedEye), circle(58, 68, 6)), 0.8, 0, 18), scaled(noteMark(), 0.42, 60, 0)...)
}

func noteMark() mark {
	return mark{key(circle(28, 80, 14), circle(76, 70, 14)), key(line(9, point{38, 80}, point{38, 20}, point{86, 10}, point{86, 70}), line(9, point{38, 32}, point{86, 22}))}
}

func sleepMark() mark {
	z := line(10, point{12, 14}, point{46, 14}, point{12, 54}, point{46, 54})
	return mark{key(placed(z, 1, 0, 36)), key(placed(z, 0.72, 42, 14)), key(placed(z, 0.5, 70, -2))}
}

func bubbleShape() shape {
	return union(box(7, 12, 93, 70, 12), polygon(2, point{24, 66}, point{48, 66}, point{22, 92}))
}

func blahMark() mark {
	return mark{key(without(bubbleShape(), union(circle(29, 41, 6), circle(50, 41, 6), circle(71, 41, 6))))}
}

func chickenMark() mark {
	return mark{
		key(union(circle(62, 28, 17), polygon(6, point{54, 34}, point{72, 40}, point{66, 70}, point{40, 76}, point{16, 58}, point{12, 34}, point{34, 50}))),
		key(circle(56, 9, 5), circle(66, 7, 5), polygon(1, point{80, 24}, point{95, 31}, point{80, 36})),
		key(line(6, point{44, 78}, point{44, 94}, point{54, 94}), line(6, point{58, 76}, point{58, 94}, point{68, 94})), {circle(66, 25, 4), toneCut, 0},
	}
}
