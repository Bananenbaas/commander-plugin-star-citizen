package telemetry

import (
	"context"
	"errors"
	"io"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/passphrase"
)

const sameLineAfter = time.Minute

const (
	noLine              = ""
	lineNoGame          = "waiting for the game"
	lineNoPassphrase    = "no passphrase found: switch on Game Telemetry in the game's options"
	lineNoGameFolder    = lineNoPassphrase + `, or put the passphrase in data\passphrase.txt`
	lineNoPassphraseYet = "the game has no passphrase yet: switch on Game Telemetry in the game's options"
	lineWrongPassphrase = "wrong passphrase: the game refused every one that was found"
	lineFileRefused     = "passphrase.txt is refused; using the game profile's passphrase"
	lineStale           = "no new data from the game"
	lineFresh           = "data from the game again"
)

func lineConnected(from passphrase.Source) string {
	return "connected to the game (passphrase from " + string(from) + ")"
}

func lineWaiting(err error) string { return lineNoGame + " (" + codeName(err) + ")" }

func lineDisconnected(err error) string {
	reason := "stream ended"
	if !errors.Is(err, io.EOF) {
		reason = codeName(err)
	}
	return "disconnected from the game (" + reason + ")"
}

func codeName(err error) string {
	code := status.Code(err)
	if code > codes.Unauthenticated {
		code = codes.Unknown
	}
	return code.String()
}

type reporter struct {
	running  context.Context
	onLink   func(catalog.Link)
	logLine  func(string)
	link     catalog.Link
	known    bool
	loggedAt map[string]time.Time
}

func newReporter(running context.Context, onLink func(catalog.Link), logLine func(string)) *reporter {
	return &reporter{running: running, onLink: onLink, logLine: logLine, loggedAt: make(map[string]time.Time)}
}

func (r *reporter) show(l catalog.Link, line string) {
	if r.running.Err() != nil || r.known && l == r.link {
		return
	}
	r.link, r.known = l, true
	r.onLink(l)
	r.log(line)
}

func (r *reporter) log(line string) {
	last, before := r.loggedAt[line]
	if r.running.Err() != nil || line == noLine || before && time.Since(last) < sameLineAfter {
		return
	}
	r.loggedAt[line] = time.Now()
	r.logLine(line)
}
