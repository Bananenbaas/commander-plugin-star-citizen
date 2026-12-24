package telemetry

import (
	"errors"
	"slices"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/connectivity"
	"google.golang.org/grpc/status"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/passphrase"
)

type outcome int

const (
	ended outcome = iota
	refused
	exhausted
	noPassphraseYet
)

func listOutcome(err error, connection connectivity.State) outcome {
	if connectionLost(err, connection) {
		return ended
	}
	switch status.Code(err) {
	case codes.Unauthenticated:
		return refused
	case codes.ResourceExhausted:
		return exhausted
	case codes.Unavailable:
		return noPassphraseYet
	}
	return ended
}

func connectionLost(err error, connection connectivity.State) bool {
	return status.Code(err) == codes.Unavailable && connection != connectivity.Ready
}

func streamOutcome(err error) outcome {
	if status.Code(err) == codes.Unauthenticated {
		return refused
	}
	return ended
}

func (w Waits) after(o outcome) time.Duration {
	switch o {
	case refused:
		return w.Refused
	case exhausted:
		return w.Exhausted
	}
	return w.Offline
}

type refusedCandidates []passphrase.Candidate

func (r refusedCandidates) next(candidates []passphrase.Candidate) (passphrase.Candidate, bool) {
	for _, c := range candidates {
		sameValue := func(before passphrase.Candidate) bool { return before.Secret.Reveal() == c.Secret.Reveal() }
		if !slices.ContainsFunc(r, sameValue) {
			return c, true
		}
	}
	return passphrase.Candidate{}, false
}

func (r refusedCandidates) after(tried passphrase.Candidate, o outcome) refusedCandidates {
	switch o {
	case refused:
		return append(r, tried)
	case exhausted:
		return r
	}
	return nil
}

func (r refusedCandidates) holdsFile() bool {
	return slices.ContainsFunc(r, func(c passphrase.Candidate) bool { return c.Source == passphrase.SourceFile })
}

func gameHasNoPassphrase(err error) bool {
	return errors.Is(err, passphrase.ErrNoPassphrase) || errors.Is(err, passphrase.ErrNoGameFolder)
}

func nothingFound(err error, looksInARow int) (l catalog.Link, line string) {
	switch {
	case !gameHasNoPassphrase(err):
		return catalog.LinkOffline, lineNoGame
	case looksInARow < 2:
		return catalog.LinkOffline, noLine
	case errors.Is(err, passphrase.ErrNoGameFolder):
		return catalog.LinkNoPassphrase, lineNoGameFolder
	}
	return catalog.LinkNoPassphrase, lineNoPassphrase
}
