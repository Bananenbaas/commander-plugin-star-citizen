package main

import (
	"flag"
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"sync"
)

const (
	pictureFolder = "assets/pictures"
	symbolFolder  = "assets/symbols"
	stateFolder   = "assets/states"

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
		all = append(all, drawing{pictureFolder + "/" + a.id + ".png", picture})
	}
	return append(append(all, symbols(symbolFolder, icons())...), symbols(stateFolder, states())...), nil
}

func symbols(folder string, list []icon) []drawing {
	images := make([]image.Image, len(list))
	var painting sync.WaitGroup
	for i := range list {
		painting.Go(func() { images[i] = paint(list[i].mark, oneColor, 1, 0, 0) })
	}
	painting.Wait()
	var all []drawing
	for i, drawn := range list {
		for _, id := range drawn.ids {
			all = append(all, drawing{folder + "/" + id + ".png", images[i]})
		}
	}
	return all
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
