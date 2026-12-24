package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const repoRoot = "../.."

func encoded(t *testing.T, img image.Image) image.Image {
	t.Helper()
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, img); err != nil {
		t.Fatal(err)
	}
	return decoded(t, buffer.Bytes())
}

func decoded(t *testing.T, data []byte) image.Image {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func pixels(img image.Image) []color.NRGBA {
	var all []color.NRGBA
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			all = append(all, color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA))
		}
	}
	return all
}

func TestPicturesAreCurrent(t *testing.T) {
	drawn, err := drawings()
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	seen := map[string]string{}
	for _, d := range drawn {
		paths = append(paths, d.path)
		committed, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(d.path)))
		if err != nil {
			t.Errorf("run go run ./tools/symbols: %v", err)
			continue
		}
		have, want := decoded(t, committed), encoded(t, d.img)
		if have.Bounds() != image.Rect(0, 0, side, side) {
			t.Errorf("%s is %v", d.path, have.Bounds())
		}
		all := pixels(have)
		if !slices.Equal(all, pixels(want)) {
			t.Errorf("%s differs from what the tool draws now: run go run ./tools/symbols", d.path)
		}
		if other, ok := seen[string(committed)]; ok {
			t.Errorf("%s and %s are the same picture", other, d.path)
		}
		seen[string(committed)] = d.path
		if strings.HasPrefix(d.path, symbolFolder+"/") {
			wantsWhiteOnTransparent(t, d.path, all)
		}
	}
	wantsNothingElse(t, paths)
}

func wantsWhiteOnTransparent(t *testing.T, path string, all []color.NRGBA) {
	t.Helper()
	clear, solid := 0, 0
	for _, p := range all {
		switch {
		case p.A == 0:
			clear++
		case p.R != 255 || p.G != 255 || p.B != 255:
			t.Errorf("%s has a pixel %v that is not white", path, p)
			return
		case p.A == 255:
			solid++
		}
	}
	if clear == 0 || solid == 0 {
		t.Errorf("%s has %d clear and %d solid pixels", path, clear, solid)
	}
}

func wantsNothingElse(t *testing.T, paths []string) {
	t.Helper()
	for _, folder := range []string{pictureFolder, symbolFolder} {
		entries, err := os.ReadDir(filepath.Join(repoRoot, filepath.FromSlash(folder)))
		if err != nil {
			t.Error(err)
			continue
		}
		for _, e := range entries {
			if path := folder + "/" + e.Name(); !slices.Contains(paths, path) {
				t.Errorf("%s is not drawn by the tool", path)
			}
		}
	}
}

func TestEveryDrawingHasItsName(t *testing.T) {
	drawn, err := drawings()
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, d := range drawn {
		got = append(got, d.path)
	}
	actionIDs := []string{"gear", "lights", "flight_ready", "quantum_mode", "mining_mode", "salvage_mode"}
	valueIDs := []string{"shields", "hull", "fuel", "quantum_fuel", "speed", "quantum_eta", "altitude", "status", "situation"}
	var want []string
	for _, id := range actionIDs {
		want = append(want, "assets/pictures/sc_"+id+".png")
	}
	for _, id := range slices.Concat(actionIDs, valueIDs) {
		want = append(want, "assets/symbols/sc_"+id+".png")
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("drawn: %q\nwant:  %q", got, want)
	}
}
