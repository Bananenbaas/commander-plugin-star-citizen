package main

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/telemetry/telemetrytest"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/texts"
)

var inBraces = regexp.MustCompile(`\{\w+\}`)

func otherLanguage() *texts.Texts {
	english, count := texts.English(), 0
	another := func(text string) string {
		if text == "" {
			return ""
		}
		count++
		keptPlaceholders := inBraces.FindAllString(text, -1)
		slices.Reverse(keptPlaceholders)
		return fmt.Sprintf("~%d~", count) + strings.Join(keptPlaceholders, "|")
	}
	replaced := func(all map[string]string) map[string]string {
		others := make(map[string]string)
		for id, text := range all {
			others[id] = another(text)
		}
		return others
	}
	other := &texts.Texts{
		Groups: replaced(english.Groups), Sets: replaced(english.Sets), Signals: replaced(english.Signals),
		Values: map[string]texts.Value{}, Actions: map[string]texts.Action{}, Words: map[texts.Word]string{},
	}
	for id, v := range english.Values {
		other.Values[id] = texts.Value{Name: another(v.Name), Examples: []string{another(v.Examples[0])}}
	}
	for id, a := range english.Actions {
		other.Actions[id] = texts.Action{Name: another(a.Name), Choice: another(a.Choice), Warning: another(a.Warning)}
	}
	for id, word := range english.Words {
		other.Words[id] = another(word)
	}
	return other
}

func whatHappens(t *testing.T, session []telemetrytest.Moment, language *texts.Texts) (changes, texts, triggered []string) {
	t.Helper()
	inBubble(t, func(t *testing.T, r *rig) {
		r.deps.texts = language
		r.features = []string{"confirm"}
		r.plays(session)
		r.press("gear", "eject")
		r.at(time.Since(r.start) + time.Second)
		for _, l := range r.seen() {
			switch l.kind {
			case "value":
				changes = append(changes, fmt.Sprintf("%v value %s %s %s empty=%v", l.at, l.id, l.color, l.symbol, l.state == ""))
				texts = append(texts, l.state)
			case "signal":
				changes = append(changes, fmt.Sprintf("%v signal %s %s", l.at, l.id, l.state))
			}
		}
		triggered = r.game.Triggered()
	})
	return changes, texts, triggered
}

func TestAnotherLanguageChangesOnlyTheTexts(t *testing.T) {
	for name, path := range map[string]string{
		"flight":    filepath.Join("testdata", "sessions", "flight.jsonl"),
		"mining":    filepath.Join("testdata", "sessions", "mining.jsonl"),
		"simulator": filepath.Join("..", "..", "tools", "scsim", "session.jsonl"),
	} {
		t.Run(name, func(t *testing.T) {
			session := readSessionFile(t, path)
			changes, shown, triggered := whatHappens(t, session, texts.English())
			otherChanges, otherShown, otherTriggered := whatHappens(t, session, otherLanguage())
			if !slices.Equal(changes, otherChanges) {
				t.Errorf("%d changes in English, %d in the other language, and not the same", len(changes), len(otherChanges))
			}
			if !slices.Equal(triggered, otherTriggered) {
				t.Errorf("sent %q in English and %q in the other language", triggered, otherTriggered)
			}
			t.Logf("%d changes in a session of %v", len(changes), session[len(session)-1].At)
			if len(changes) < 200 || slices.Equal(shown, otherShown) {
				t.Errorf("%d changes, and the texts are the same: %v", len(changes), slices.Equal(shown, otherShown))
			}
		})
	}
}
