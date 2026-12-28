package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"

	"google.golang.org/grpc/grpclog"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/passphrase"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/telemetry"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/texts"
)

var version = "dev"

func main() {
	if slices.Equal(os.Args[1:], []string{"-version"}) {
		fmt.Println(version)
		return
	}
	silenceLibraries()
	search := &passphraseSearch{
		pluginDir:       pluginDir(),
		runningGame:     passphrase.RunningGame,
		defaultChannels: passphrase.DefaultChannels,
	}
	if run(context.Background(), os.Stdin, os.Stdout, shipped(search)) != nil {
		os.Exit(1)
	}
}

func silenceLibraries() {
	grpclog.SetLoggerV2(grpclog.NewLoggerV2(io.Discard, io.Discard, io.Discard))
	log.SetOutput(io.Discard)
}

func pluginDir() string {
	program, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(program)
}

func shipped(search *passphraseSearch) deps {
	return deps{
		candidates:  search.candidates,
		forget:      search.finder.Forget,
		fileIgnored: search.fileIgnored,
		waits:       telemetry.DefaultWaits,
		texts:       texts.English(),
	}
}

type passphraseSearch struct {
	finder          passphrase.Finder
	pluginDir       string
	runningGame     func() passphrase.Game
	defaultChannels []string
}

func (s *passphraseSearch) candidates() ([]passphrase.Candidate, error) {
	return s.finder.Find(passphrase.Options{
		PluginDir:        s.pluginDir,
		Game:             s.runningGame(),
		FallbackChannels: s.defaultChannels,
	})
}

func (s *passphraseSearch) fileIgnored() bool { return s.finder.FileIgnored(s.pluginDir) }
