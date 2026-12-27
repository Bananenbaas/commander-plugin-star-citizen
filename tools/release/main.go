package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	version := flag.String("version", "", "the `tag` of the release, such as v0.1.0")
	from := flag.String("from", filepath.Join("dist", pluginID), "the built `folder`")
	to := flag.String("to", filepath.Join("dist", "release"), "the `folder` for the files of the release")
	flag.Parse()
	if err := makeRelease(*version, *from, *to); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
