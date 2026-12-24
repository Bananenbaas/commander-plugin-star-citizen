package main

import (
	"flag"
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"
)

const (
	pictureFolder = "assets/pictures"
	symbolFolder  = "assets/symbols"

	markScale = 0.7
	markLeft  = 15
	wordSize  = 29
	wordLine  = 98
)

type drawing struct {
	path string
	img  image.Image
}

func drawings() ([]drawing, error) {
	var all []drawing
	for _, a := range actions() {
		picture, err := drawWordedPicture(a)
		if err != nil {
			return nil, err
		}
		all = append(all, drawing{pictureFolder + "/sc_" + a.id + ".png", picture}, symbol(a.id, a.mark))
	}
	for _, v := range values() {
		all = append(all, symbol(v.id, v.mark))
	}
	return all, nil
}

func symbol(id string, m mark) drawing {
	return drawing{symbolFolder + "/sc_" + id + ".png", paint(m, oneColor, 1, 0, 0)}
}

func drawWordedPicture(a action) (image.Image, error) {
	img := paint(a.mark, threeColors(a.color), markScale, markLeft, 0)
	return img, writeWord(img, a.word, wordSize, wordLine)
}

func main() {
	root := flag.String("root", ".", "the `folder` of the repo")
	flag.Parse()
	if err := write(*root); err != nil {
		log.Fatal(err)
	}
}

func write(root string) error {
	all, err := drawings()
	if err != nil {
		return err
	}
	for _, d := range all {
		if err := save(filepath.Join(root, filepath.FromSlash(d.path)), d.img); err != nil {
			return err
		}
	}
	return nil
}

func save(path string, img image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
