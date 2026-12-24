package main

import "image/color"

type tone int

const (
	toneKey tone = iota
	toneLight
	toneDeep
)

type part struct {
	shape shape
	tone  tone
	gap   float64
}

type mark []part

type action struct {
	id    string
	word  string
	color color.NRGBA
	mark  mark
}

type value struct {
	id   string
	mark mark
}

var (
	green  = color.NRGBA{0x30, 0xe0, 0x70, 0xff}
	orange = color.NRGBA{0xff, 0x90, 0x00, 0xff}
	blue   = color.NRGBA{0x00, 0xaa, 0xff, 0xff}
	amber  = color.NRGBA{0xff, 0xaa, 0x00, 0xff}
	purple = color.NRGBA{0xa0, 0x40, 0xff, 0xff}
	teal   = color.NRGBA{0x00, 0xd0, 0xa0, 0xff}
)

func actions() []action {
	return []action{
		{"gear", "GEAR", green, gearMark()},
		{"lights", "LIGHTS", amber, lightsMark()},
		{"flight_ready", "READY", blue, readyMark()},
		{"quantum_mode", "QUANTUM", purple, quantumMark()},
		{"mining_mode", "MINING", orange, miningMark()},
		{"salvage_mode", "SALVAGE", teal, salvageMark()},
	}
}

func values() []value {
	return []value{
		{"shields", shieldMark()},
		{"hull", hullMark()},
		{"fuel", fuelMark()},
		{"quantum_fuel", quantumFuelMark()},
		{"speed", speedMark()},
		{"quantum_eta", etaMark()},
		{"altitude", altitudeMark()},
		{"status", statusMark()},
		{"situation", situationMark()},
	}
}

func gearMark() mark {
	return mark{
		{line(8, point{52, 50}, point{76, 24}), toneLight, 0},
		{line(11, point{50, 24}, point{50, 70}), toneLight, 0},
		{polygon(3, point{8, 21}, point{30, 7}, point{92, 7}, point{92, 23}, point{12, 23}), toneKey, 0},
		{circle(50, 72, 23), toneKey, 5},
		{circle(50, 72, 7), toneLight, 5},
	}
}

func lightsMark() mark {
	face := polygon(0, point{-10, -10}, point{44, -10}, point{44, 110}, point{-10, 110})
	return mark{
		{common(circle(44, 50, 39), face), toneKey, 0},
		{line(10, point{59, 50}, point{95, 50}), toneLight, 0},
		{line(10, point{57, 26}, point{89, 12}), toneLight, 0},
		{line(10, point{57, 74}, point{89, 88}), toneLight, 0},
	}
}

func shipUp() shape {
	return polygon(2,
		point{46, 7}, point{57, 40}, point{86, 62}, point{86, 72}, point{58, 66},
		point{58, 82}, point{34, 82}, point{34, 66}, point{6, 72}, point{6, 62}, point{35, 40})
}

func readyMark() mark {
	return mark{
		{shipUp(), toneKey, 0},
		{line(12, point{52, 74}, point{66, 88}, point{92, 54}), toneLight, 6},
	}
}

func quantumMark() mark {
	return mark{
		{arc(9, 56, 50, 17, 41, 0, 360), toneKey, 0},
		{line(8, point{8, 32}, point{30, 32}), toneKey, 0},
		{line(8, point{8, 68}, point{30, 68}), toneKey, 0},
		{line(8, point{6, 50}, point{56, 50}), toneLight, 5},
		{polygon(2, point{95, 50}, point{55, 28}, point{64, 50}, point{55, 72}), toneLight, 5},
	}
}

func miningMark() mark {
	return mark{
		{polygon(3, point{28, 93}, point{18, 80}, point{32, 64}, point{57, 57}, point{82, 62}, point{94, 79}, point{85, 93}), toneDeep, 0},
		{line(7, point{57, 58}, point{64, 70}, point{55, 81}), toneLight, 0},
		{line(8, point{36, 36}, point{56, 57}), toneLight, 5},
		{polygon(2, point{17, 5}, point{29, 17}, point{17, 29}, point{5, 17}), toneKey, 0},
		{line(10, point{20, 20}, point{27, 27}), toneKey, 0},
		{line(8, point{60, 41}, point{63, 24}), toneKey, 0},
		{line(8, point{72, 47}, point{87, 34}), toneKey, 0},
		{line(8, point{38, 56}, point{20, 58}), toneKey, 4},
	}
}

func salvageMark() mark {
	rivets := union(circle(17, 38, 5), circle(17, 82, 5), circle(61, 82, 5))
	plate := polygon(3, point{7, 28}, point{32, 28}, point{71, 67}, point{71, 92}, point{7, 92})
	return mark{
		{without(plate, rivets), toneDeep, 0},
		{polygon(3, point{35, 31}, point{68, 64}, point{35, 64}), toneLight, 4},
		{polygon(1, point{80, 17}, point{83, 20}, point{75, 60}, point{40, 25}), toneKey, 0},
		{circle(88, 12, 9), toneKey, 5},
	}
}

func shieldMark() mark {
	outline := polygon(3, point{50, 8}, point{84, 20}, point{84, 48}, point{78, 66}, point{66, 81}, point{50, 91},
		point{34, 81}, point{22, 66}, point{16, 48}, point{16, 20})
	hollow := common(grown(outline, -10), polygon(0, point{50, 0}, point{100, 0}, point{100, 100}, point{50, 100}))
	return mark{{without(outline, hollow), toneKey, 0}}
}

func hullMark() mark {
	return mark{{placed(shipUp(), 1, 4, 5), toneKey, 0}}
}

func dropShape() shape {
	return union(circle(50, 64, 27), polygon(1, point{50, 8}, point{73, 50}, point{27, 50}))
}

func fuelMark() mark {
	return mark{{without(dropShape(), arc(7, 50, 64, 15, 15, 80, 170)), toneKey, 0}}
}

func quantumFuelMark() mark {
	return mark{
		{placed(dropShape(), 0.78, 11, 8), toneKey, 0},
		{arc(8, 50, 56, 42, 20, -35, 215), toneKey, 5},
	}
}

func statusMark() mark {
	return mark{
		{without(box(8, 14, 92, 74, 7), box(18, 24, 82, 64, 3)), toneKey, 0},
		{polygon(2, point{42, 33}, point{62, 44}, point{42, 55}), toneKey, 0},
		{line(10, point{32, 88}, point{68, 88}), toneKey, 0},
	}
}

func situationMark() mark {
	return mark{
		{line(16, point{30, 14}, point{38, 60}), toneKey, 0},
		{line(16, point{40, 64}, point{76, 64}), toneKey, 0},
		{line(9, point{52, 44}, point{76, 44}), toneKey, 0},
		{line(10, point{58, 66}, point{58, 88}), toneKey, 0},
		{line(10, point{36, 90}, point{80, 90}), toneKey, 0},
	}
}

func speedMark() mark {
	return mark{
		{arc(11, 50, 58, 39, 39, 150, 390), toneKey, 0},
		{line(10, point{50, 58}, point{71, 36}), toneKey, 5},
		{circle(50, 58, 11), toneKey, 0},
	}
}

func etaMark() mark {
	return mark{
		{without(circle(50, 50, 42), circle(50, 50, 31)), toneKey, 0},
		{line(9, point{50, 29}, point{50, 50}, point{67, 50}), toneKey, 0},
	}
}

func altitudeMark() mark {
	return mark{
		{line(11, point{12, 90}, point{88, 90}), toneKey, 0},
		{line(12, point{50, 36}, point{50, 68}), toneKey, 0},
		{polygon(2, point{50, 8}, point{76, 38}, point{24, 38}), toneKey, 0},
	}
}
