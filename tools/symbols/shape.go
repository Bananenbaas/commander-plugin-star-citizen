package main

import "math"

type shape func(x, y float64) float64

type point struct{ x, y float64 }

func circle(cx, cy, r float64) shape {
	return func(x, y float64) float64 { return math.Hypot(x-cx, y-cy) - r }
}

func line(width float64, points ...point) shape {
	return func(x, y float64) float64 {
		best := math.Inf(1)
		for i := 1; i < len(points); i++ {
			best = min(best, segmentDistance(x, y, points[i-1], points[i]))
		}
		return best - width/2
	}
}

func segmentDistance(x, y float64, a, b point) float64 {
	dx, dy := b.x-a.x, b.y-a.y
	along := ((x-a.x)*dx + (y-a.y)*dy) / (dx*dx + dy*dy)
	along = max(0, min(1, along))
	return math.Hypot(x-a.x-along*dx, y-a.y-along*dy)
}

func polygon(rounding float64, points ...point) shape {
	return func(x, y float64) float64 {
		best := math.Inf(1)
		inside := false
		for i, a := range points {
			b := points[(i+1)%len(points)]
			best = min(best, segmentDistance(x, y, a, b))
			if (a.y > y) != (b.y > y) && x < (b.x-a.x)*(y-a.y)/(b.y-a.y)+a.x {
				inside = !inside
			}
		}
		if inside {
			best = -best
		}
		return best - rounding
	}
}

func box(x0, y0, x1, y1, rounding float64) shape {
	return polygon(rounding,
		point{x0 + rounding, y0 + rounding}, point{x1 - rounding, y0 + rounding},
		point{x1 - rounding, y1 - rounding}, point{x0 + rounding, y1 - rounding})
}

func arc(width, cx, cy, rx, ry, fromDegrees, toDegrees float64) shape {
	const steps = 48
	points := make([]point, steps+1)
	for i := range points {
		angle := (fromDegrees + (toDegrees-fromDegrees)*float64(i)/steps) * math.Pi / 180
		points[i] = point{cx + rx*math.Cos(angle), cy + ry*math.Sin(angle)}
	}
	return line(width, points...)
}

func union(shapes ...shape) shape {
	return func(x, y float64) float64 {
		best := math.Inf(1)
		for _, s := range shapes {
			best = min(best, s(x, y))
		}
		return best
	}
}

func common(a, b shape) shape {
	return func(x, y float64) float64 { return max(a(x, y), b(x, y)) }
}

func without(a, b shape) shape {
	return func(x, y float64) float64 { return max(a(x, y), -b(x, y)) }
}

func grown(s shape, by float64) shape {
	return func(x, y float64) float64 { return s(x, y) - by }
}

func placed(s shape, scale, left, top float64) shape {
	return func(x, y float64) float64 { return s((x-left)/scale, (y-top)/scale) * scale }
}
