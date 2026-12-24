package telemetrytest

import (
	"strings"
	"testing"
	"time"
)

func TestReadSession(t *testing.T) {
	session, err := ReadSession(strings.NewReader(`{"ms":107,"frame":{"game":{"state":"GAME_STATE_LOADING"}}}
{"ms":2007}
`))
	if err != nil {
		t.Fatal(err)
	}
	if len(session) != 2 || session[0].At != 107*time.Millisecond || session[0].GameIsOff() || !session[1].GameIsOff() {
		t.Errorf("got %v", session)
	}
	if got := session[0].Frame.GetGame().GetState().String(); got != "GAME_STATE_LOADING" {
		t.Errorf("game state %s", got)
	}
}

func TestReadSessionNamesTheBadLine(t *testing.T) {
	const good = `{"ms":7,"frame":{}}` + "\n"
	for name, bad := range map[string]string{
		"not JSON":      `{`,
		"unknown field": `{"ms":8,"frame":{"nonsense":1}}`,
		"time goes on":  `{"ms":7,"frame":{}}`,
		"line too long": `{"ms":8,"frame":{` + strings.Repeat(" ", maxSessionLine) + `}}`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := ReadSession(strings.NewReader(good + bad + "\n"))
			if err == nil || !strings.Contains(err.Error(), "line 2") {
				t.Errorf("got %v", err)
			}
		})
	}
}

func TestReadSessionRefusesAnEmptyOne(t *testing.T) {
	if _, err := ReadSession(strings.NewReader("")); err == nil {
		t.Error("no error")
	}
}
