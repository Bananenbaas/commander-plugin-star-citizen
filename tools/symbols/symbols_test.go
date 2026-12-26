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
	"sync"
	"testing"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/texts"
)

const repoRoot = "../.."

func encoded(t *testing.T, img image.Image) image.Image {
	t.Helper()
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, img); err != nil {
		t.Error(err)
	}
	return decoded(t, buffer.Bytes())
}

func decoded(t *testing.T, data []byte) image.Image {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Error(err)
		return image.NewRGBA(image.Rectangle{})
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
	seen := map[string]drawing{}
	images := make([][2][]color.NRGBA, len(drawn))
	var comparing sync.WaitGroup
	for i, d := range drawn {
		comparing.Go(func() {
			if file, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(d.path))); err == nil {
				images[i] = [2][]color.NRGBA{pixels(decoded(t, file)), pixels(encoded(t, d.img))}
			}
		})
	}
	comparing.Wait()
	for i, d := range drawn {
		paths = append(paths, d.path)
		committed, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(d.path)))
		if err != nil {
			t.Errorf("run go run ./tools/symbols: %v", err)
			continue
		}
		all, want := images[i][0], images[i][1]
		if len(all) != side*side {
			t.Errorf("%s has %d pixels", d.path, len(all))
		}
		if !slices.Equal(all, want) {
			t.Errorf("%s differs from what the tool draws now: run go run ./tools/symbols", d.path)
		}
		isState := strings.Contains(d.path, "-")
		if strings.HasPrefix(d.path, symbolFolder+"/") && !isState {
			if other, ok := seen[string(committed)]; ok && other.img != d.img {
				t.Errorf("%s and %s look the same", other.path, d.path)
			}
			seen[string(committed)] = d
		}
		if !strings.HasPrefix(d.path, pictureFolder+"/") {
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

func TestEveryValueAndActionHasItsSymbol(t *testing.T) {
	hello := catalog.New(texts.English()).Hello([]string{catalog.FeatureConfirm})
	offered := map[string]bool{}
	for _, e := range slices.Concat(hello.Values, hello.Actions) {
		offered[e.ID] = true
	}
	drawn := map[string]bool{}
	for _, i := range icons() {
		for _, id := range i.ids {
			if drawn[id] {
				t.Errorf("%s is drawn twice", id)
			}
			drawn[id] = true
			if !offered[id] {
				t.Errorf("%s is no value or action", id)
			}
		}
	}
	for id := range offered {
		if !drawn[id] {
			t.Errorf("%s has no symbol", id)
		}
	}
}

func TestEveryStateOfAValueLooksDifferent(t *testing.T) {
	values := texts.English().Values
	of := map[string][]string{}
	images := map[string]string{}
	for _, d := range symbols(symbolFolder, states()) {
		id, state, isState := strings.Cut(strings.TrimSuffix(filepath.Base(d.path), ".png"), "-")
		if _, known := values[id]; !known || !isState {
			t.Errorf("%s is no state of a value", d.path)
		}
		look := id + string(d.img.(*image.RGBA).Pix)
		if other, seen := images[look]; seen {
			t.Errorf("%s and %s of %s look the same", other, state, id)
		}
		images[look] = state
		of[id] = append(of[id], state)
	}
	for id, v := range values {
		states := of[id]
		if len(states) > 0 && id != "shields" && len(states) != len(v.Examples) {
			t.Errorf("%s has the states %q and the icons %q", id, v.Examples, states)
		}
	}
}
