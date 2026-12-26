package main

import (
	_ "embed"
	"image"
	"image/color"
	"image/draw"
	"math"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

const (
	side = 304
	unit = 100.0 / side
)

//go:embed font/BarlowCondensed-SemiBold.ttf
var wordFont []byte

var (
	white = color.NRGBA{0xff, 0xff, 0xff, 0xff}
	pale  = color.NRGBA{0xf2, 0xf6, 0xfa, 0xff}
)

func dimmed(c color.NRGBA, share float64) color.NRGBA {
	return color.NRGBA{uint8(float64(c.R) * share), uint8(float64(c.G) * share), uint8(float64(c.B) * share), 0xff}
}

func oneColor(tone) color.NRGBA { return white }

func threeColors(key color.NRGBA) func(tone) color.NRGBA {
	return func(t tone) color.NRGBA {
		switch t {
		case toneLight:
			return pale
		case toneDeep:
			return dimmed(key, 0.55)
		}
		return key
	}
}

func coverage(s shape) *image.Alpha {
	const block = 8
	const farFromTheEdge = (block/2*math.Sqrt2 + 1) * unit
	mask := image.NewAlpha(image.Rect(0, 0, side, side))
	for top := 0; top < side; top += block {
		for left := 0; left < side; left += block {
			middle := s((float64(left)+block/2)*unit, (float64(top)+block/2)*unit)
			if middle > farFromTheEdge {
				continue
			}
			for py := top; py < top+block; py++ {
				for px := left; px < left+block; px++ {
					mask.Pix[py*mask.Stride+px] = share(s, px, py, middle < -farFromTheEdge)
				}
			}
		}
	}
	return mask
}

func share(s shape, px, py int, isInside bool) uint8 {
	if isInside {
		return 255
	}
	distance := s((float64(px)+0.5)*unit, (float64(py)+0.5)*unit)
	return uint8(max(0, min(1, 0.5-distance/unit))*255 + 0.5)
}

func erase(dst *image.RGBA, mask *image.Alpha) {
	for i, a := range mask.Pix {
		keep := 255 - uint32(a)
		for channel := range 4 {
			at := i*4 + channel
			dst.Pix[at] = uint8(uint32(dst.Pix[at]) * keep / 255)
		}
	}
}

func paint(m mark, colors func(tone) color.NRGBA, scale, left, top float64) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, side, side))
	for _, p := range m {
		s := placed(p.shape, scale, left, top)
		if p.gap > 0 {
			erase(dst, coverage(grown(s, p.gap*scale)))
		}
		if p.tone == toneCut {
			erase(dst, coverage(s))
			continue
		}
		draw.DrawMask(dst, dst.Bounds(), image.NewUniform(colors(p.tone)), image.Point{}, coverage(s), image.Point{}, draw.Over)
	}
	return dst
}

func writeWord(dst *image.RGBA, word string, size, baseline float64) error {
	parsed, err := opentype.Parse(wordFont)
	if err != nil {
		return err
	}
	face, err := opentype.NewFace(parsed, &opentype.FaceOptions{Size: size / unit, DPI: 72})
	if err != nil {
		return err
	}
	defer face.Close()
	drawer := font.Drawer{Dst: dst, Src: image.NewUniform(pale), Face: face, Dot: fixed.Point26_6{
		X: (fixed.I(side) - font.MeasureString(face, word)) / 2,
		Y: fixed.Int26_6(baseline / unit * 64),
	}}
	drawer.DrawString(word)
	return nil
}
