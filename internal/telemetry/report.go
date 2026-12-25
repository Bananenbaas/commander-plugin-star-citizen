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
	lineNoAnswer        = lineNoGame + " (Unavailable)"
	lineNoPassphrase    = "no passphrase found: switch on Game Telemetry in the game's options"
	lineNoGameFolder    = lineNoPassphrase + `, or put the passphrase in data\passphrase.txt`
	lineNoPassphraseYet = "the game has no passphrase yet: switch on Game Telemetry in the game's options"
	lineWrongPassphrase = "wrong passphrase: the game rejected every passphrase the plugin found; " + lineCopyPassphrase
	lineCopyPassphrase  = `copy the right one from the game's options into data\passphrase.txt`
	lineNotAnswering    = "the game is running but not responding to the plugin: if it has finished loading, switch on Game Telemetry in the game's options"
	lineFileRefused     = "the game rejected the passphrase in passphrase.txt; using the one from the game's settings files"
	lineStale           = "no new data from the game"
	lineFresh           = "receiving data from the game again"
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

func givesReason(line string) bool {
	return line != noLine && line != lineNoGame && line != lineNoAnswer
}

type reporter struct {
	running context.Context
	onLink  func(catalog.Link)
	logLine func(string)

	link          catalog.Link
	known         bool
	linkLine      string
	usedSinceLink map[string]bool

	lastLine    string
	loggedAt    map[string]time.Time
	linkLineDue *time.Timer
}

func newReporter(running context.Context, onLink func(catalog.Link), logLine func(string)) *reporter {
	r := &reporter{
		running:     running,
		onLink:      onLink,
		logLine:     logLine,
		loggedAt:    make(map[string]time.Time),
		linkLineDue: time.NewTimer(sameLineAfter),
	}
	r.linkLineDue.Stop()
	return r
}

func (r *reporter) show(l catalog.Link, line string) {
	if r.running.Err() != nil {
		return
	}
	if !r.known || l != r.link {
		r.link, r.known = l, true
		r.usedSinceLink = make(map[string]bool)
		r.onLink(l)
	} else if gameClosed := r.linkLine == lineNotAnswering && line == lineNoGame; gameClosed {
		r.usedSinceLink = make(map[string]bool)
	} else if r.usedSinceLink[line] || r.linkLine != noLine && !givesReason(line) {
		return
	}
	r.linkLine = line
	r.usedSinceLink[line] = true
	r.logLinkLine()
}

func (r *reporter) logLinkLine() {
	r.linkLineDue.Stop()
	if r.linkLine == noLine || r.linkLine == r.lastLine {
		return
	}
	if wait := r.heldBackFor(r.linkLine); wait > 0 {
		r.linkLineDue.Reset(wait)
		return
	}
	r.log(r.linkLine)
}

func (r *reporter) log(line string) {
	if r.running.Err() != nil || r.heldBackFor(line) > 0 {
		return
	}
	r.loggedAt[line] = time.Now()
	r.lastLine = line
	r.logLine(line)
}

func (r *reporter) heldBackFor(line string) time.Duration {
	last, before := r.loggedAt[line]
	if !before {
		return 0
	}
	return sameLineAfter - time.Since(last)
}
