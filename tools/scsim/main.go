package main

import (
	"bytes"
	"context"
	_ "embed"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/passphrase"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/telemetry"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/telemetry/telemetrytest"
)

const acceptedPassphrase = "simulator"

const usage = `A fake Star Citizen, to see the plugin work without the game.

Write the word %s in the file data\passphrase.txt in the plugin's folder and
switch the plugin on. Delete the file when you are done.

`

//go:embed session.jsonl
var builtInSession []byte

func main() {
	if err := start(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func start() error {
	path := flag.String("session", "", "play this `file` in place of the built-in session")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), usage, acceptedPassphrase)
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() > 0 {
		return fmt.Errorf("unknown argument %q", flag.Arg(0))
	}
	session, err := openSession(*path)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	gameRuns := func() bool { return passphrase.RunningGame().Running }
	return newSimulator(session, os.Stdout, gameRuns).run(ctx, telemetry.Addr)
}

func openSession(path string) ([]telemetrytest.Moment, error) {
	var from io.Reader = bytes.NewReader(builtInSession)
	if path != "" {
		file, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer file.Close()
		from = file
	}
	return telemetrytest.ReadSession(from)
}
