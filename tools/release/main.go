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
	built := flag.String("describe", "", "write "+infoFile+" in this built `folder` with the version that its program says, and do nothing else")
	flag.Parse()
	var err error
	if *built != "" {
		err = describe(*built)
	} else {
		err = makeRelease(*version, *from, *to)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
