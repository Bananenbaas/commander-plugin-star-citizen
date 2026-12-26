package main

import "math"

var center = point{50, 50}

func key(shapes ...shape) part { return part{union(shapes...), toneKey, 0} }

func over(gap float64, shapes ...shape) part { return part{union(shapes...), toneKey, gap} }

func scaled(m mark, scale, left, top float64) mark {
	var out mark
	for _, p := range m {
		out = append(out, part{placed(p.shape, scale, left, top), p.tone, p.gap * scale})
	}
	return out
}

func joined(marks ...mark) mark {
	var out mark
	for _, m := range marks {
		out = append(out, m...)
	}
	return out
}

func turned(s shape, degrees float64) shape {
	sin, cos := math.Sincos(degrees * math.Pi / 180)
	return func(x, y float64) float64 {
		x, y = x-center.x, y-center.y
		return s(center.x+x*cos+y*sin, center.y-x*sin+y*cos)
	}
}

func mirrored(s shape) shape { return func(x, y float64) float64 { return s(100-x, y) } }

func flipped(s shape) shape { return func(x, y float64) float64 { return s(x, 100-y) } }

func each(m mark, change func(shape) shape) mark {
	var out mark
	for _, p := range m {
		out = append(out, part{change(p.shape), p.tone, p.gap})
	}
	return out
}

func ring(cx, cy, r, width float64) shape {
	return without(circle(cx, cy, r+width/2), circle(cx, cy, r-width/2))
}

func hollow(s shape, width float64) shape { return without(s, grown(s, -width)) }

func arrow(width float64, from, to point) shape {
	length := math.Hypot(to.x-from.x, to.y-from.y)
	dx, dy := (to.x-from.x)/length, (to.y-from.y)/length
	size := width * 1.9
	neck := point{to.x - dx*size, to.y - dy*size}
	head := polygon(1, to,
		point{neck.x - dy*size*0.8, neck.y + dx*size*0.8},
		point{neck.x + dy*size*0.8, neck.y - dx*size*0.8})
	return union(line(width, from, neck), head)
}

func star(points int, outer, inner float64) shape {
	corners := make([]point, 2*points)
	for i := range corners {
		r := outer
		if i%2 == 1 {
			r = inner
		}
		sin, cos := math.Sincos(math.Pi * float64(i) / float64(points))
		corners[i] = point{50 + r*sin, 50 - r*cos}
	}
	return polygon(1, corners...)
}

func hexagon(cx, cy, r float64) shape {
	corners := make([]point, 6)
	for i := range corners {
		sin, cos := math.Sincos(math.Pi * float64(i) / 3)
		corners[i] = point{cx + r*sin, cy - r*cos}
	}
	return polygon(2, corners...)
}

func below(y float64) shape { return func(_, at float64) float64 { return y - at } }

func above(y float64) shape { return func(_, at float64) float64 { return at - y } }

const (
	badgeX = 79
	badgeY = 79
)

type badge part

func disc(glyph ...shape) badge {
	return badge{without(circle(badgeX, badgeY, 20), union(glyph...)), toneKey, 5}
}

func withBadge(m mark, b badge) mark {
	return append(scaled(m, 0.88, -1, -2), part(b))
}

func deployed() badge {
	return disc(line(6, point{79, 67}, point{79, 88}), line(6, point{70, 80}, point{79, 90}, point{88, 80}))
}
func retracted() badge {
	return disc(line(6, point{79, 91}, point{79, 70}), line(6, point{70, 78}, point{79, 68}, point{88, 78}))
}
func switchedOn() badge {
	return disc(line(6.5, point{69, 80}, point{76, 87}, point{89, 72}))
}
func switchedOff() badge {
	return disc(line(6.5, point{71, 71}, point{87, 87}), line(6.5, point{87, 71}, point{71, 87}))
}
func more() badge {
	return disc(line(6.5, point{68, 79}, point{90, 79}), line(6.5, point{79, 68}, point{79, 90}))
}
func less() badge { return disc(line(6.5, point{68, 79}, point{90, 79})) }
func next() badge { return disc(line(7, point{74, 68}, point{85, 79}, point{74, 90})) }
func previous() badge {
	return disc(line(7, point{84, 68}, point{73, 79}, point{84, 90}))
}
func swapped() badge {
	return disc(line(5, point{67, 74}, point{89, 74}, point{83, 68}), line(5, point{91, 84}, point{69, 84}, point{75, 90}))
}
func timed() badge { return disc(line(5.5, point{79, 66}, point{79, 80}, point{88, 85})) }
func reset() badge {
	return disc(arc(5, badgeX, badgeY, 10, 10, -40, 230), polygon(0.5, point{92, 65}, point{92, 77}, point{80, 73}))
}
func centered() badge {
	return disc(circle(badgeX, badgeY, 4), line(4, point{79, 64}, point{79, 71}), line(4, point{79, 87}, point{79, 94}),
		line(4, point{64, 79}, point{71, 79}), line(4, point{87, 79}, point{94, 79}))
}
func boosted() badge {
	return disc(line(5, point{70, 79}, point{79, 70}, point{88, 79}), line(5, point{70, 89}, point{79, 80}, point{88, 89}))
}
func powered() badge {
	return disc(polygon(0.5, point{82, 63}, point{69, 81}, point{77, 81}, point{75, 95}, point{89, 75}, point{80, 75}))
}
func resisting() badge {
	return disc(line(5, point{67, 79}, point{80, 79}), line(5, point{75, 72}, point{81, 79}, point{75, 86}), line(5, point{89, 68}, point{89, 90}))
}
func damping() badge {
	return disc(line(5, point{64, 79}, point{70, 68}, point{76, 88}, point{82, 73}, point{87, 82}, point{94, 79}))
}
func personal() badge {
	return disc(circle(badgeX, 73, 6), common(circle(badgeX, 95, 13), above(91)))
}
func locked() badge {
	return disc(box(70, 77, 88, 90, 2), arc(4, badgeX, 77, 6, 8, 180, 360))
}
func protected() badge {
	return disc(polygon(1, point{79, 66}, point{88, 70}, point{88, 80}, point{79, 91}, point{70, 80}, point{70, 70}))
}
func peaked() badge {
	return disc(line(5, point{68, 69}, point{90, 69}), line(5, point{79, 91}, point{79, 78}), line(5, point{71, 84}, point{79, 76}, point{87, 84}))
}
func aimed() badge {
	return disc(ring(badgeX, badgeY, 8, 4), line(4, point{79, 65}, point{79, 93}), line(4, point{65, 79}, point{93, 79}))
}
func steered() badge {
	return disc(polygon(1, point{88, 68}, point{79, 91}, point{76, 81}, point{67, 78}))
}
func tagged() badge {
	return disc(line(5, point{69, 73}, point{89, 73}), line(5, point{69, 84}, point{82, 84}))
}
func filled() badge {
	return disc(line(6, point{71, 88}, point{71, 82}), line(6, point{79, 88}, point{79, 76}), line(6, point{87, 88}, point{87, 69}))
}

func warned() badge {
	sign := polygon(4, point{77, 60}, point{95, 91}, point{59, 91})
	return badge{without(sign, union(line(6, point{77, 70}, point{77, 79}), circle(77, 88, 3.6))), toneKey, 5}
}

func cautioned() badge {
	sign := polygon(4, point{77, 60}, point{95, 91}, point{59, 91})
	return badge{union(hollow(sign, 6), line(4.5, point{77, 71}, point{77, 78}), circle(77, 84, 2.6)), toneKey, 5}
}

func alarmed() badge {
	sign := star(9, 45, 33)
	return badge{without(placed(sign, 0.54, 49, 48), union(line(6, point{71, 65}, point{71, 77}), circle(71, 85, 3.4), line(6, point{81, 65}, point{81, 77}), circle(81, 85, 3.4))), toneKey, 5}
}

func numbered(n int) badge {
	const left, right, top, middle, bottom = 73, 85, 68, 79, 90
	bars := map[rune]shape{
		'a': line(5, point{left, top}, point{right, top}),
		'b': line(5, point{right, top}, point{right, middle}),
		'c': line(5, point{right, middle}, point{right, bottom}),
		'd': line(5, point{left, bottom}, point{right, bottom}),
		'e': line(5, point{left, middle}, point{left, bottom}),
		'f': line(5, point{left, top}, point{left, middle}),
		'g': line(5, point{left, middle}, point{right, middle}),
		'i': line(5.5, point{74, 73}, point{80, 68}, point{80, 91}),
	}
	var digit []shape
	for _, bar := range []string{"abcdef", "i", "abged", "abgcd", "fgbc", "afgcd", "afgedc", "abc", "abcdefg"}[n] {
		digit = append(digit, bars[bar])
	}
	return disc(digit...)
}

func atTop(b badge) part { return part{placed(b.shape, 0.85, 12, -46), b.tone, b.gap} }

func withBadgeAtTopOf(m mark, b badge) mark { return append(scaled(m, 0.9, 0, 10), atTop(b)) }

func withBadgeAtTop(m mark) mark { return withBadgeAtTopOf(m, powered()) }

func withBadgeAtTopLeft(m mark) mark { return withBadgeAtTopOf(m, next()) }
