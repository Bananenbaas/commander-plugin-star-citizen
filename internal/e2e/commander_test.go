package e2e

import (
	"os/exec"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Bananenbaas/commander-plugins/protocol"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/frametest"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/telemetry/telemetrytest"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/texts"
)

const (
	secret                = "secret"
	displayName           = "SC Link (unofficial)"
	doesNotKnowFailed     = `unknown message "failed"; ignored`
	frameEvery            = 50 * time.Millisecond
	valuesThatFollowSpeed = 2
	maxChangesInSecond    = 3 * valuesThatFollowSpeed
)

type game struct {
	*telemetrytest.Fake
	sequence uint64
}

func startGame(t *testing.T) (g *game, addr string) {
	t.Helper()
	g = &game{Fake: telemetrytest.New()}
	g.Accept(secret)
	var names []string
	for _, a := range catalog.Actions {
		names = append(names, a.Game)
	}
	g.Actions(names...)
	return g, telemetrytest.Listen(t, g.Fake)
}

func (g *game) show(f *pb.TelemetryStreamResponse) {
	g.sequence++
	g.Send(frametest.Seq(f, g.sequence))
}

func (g *game) waitForStreams(t *testing.T, want int) {
	t.Helper()
	for deadline := time.Now().Add(patience); ; time.Sleep(10 * time.Millisecond) {
		got := 0
		for _, c := range g.Calls() {
			if c.Method == telemetrytest.Stream {
				got++
			}
		}
		if got == want {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d streams opened, want %d", got, want)
		}
	}
}

func inFlight(speed int) *pb.TelemetryStreamResponse {
	f := frametest.Pilot()
	f.Vehicle.State.Flight.Instruments.Speed = float32(speed)
	return f
}

func TestRealCommander(t *testing.T) {
	program := hostProgram(t)
	folder := newConfiguration(t, secret)
	buildPlugin(t, folder)
	g, addr := startGame(t)
	c := startCommander(t, program, folder, addr)
	t.Cleanup(func() { t.Logf("Commander's log:\n%s", strings.Join(c.logs(), "\n")) })

	if a := c.shows(); a.Plugin.On || a.Plugin.Asked || a.Plugin.Status != "Off" {
		t.Errorf("before it is switched on: %+v", *a.Plugin)
	}
	c.mustDo("on", pluginID)
	c.wantsWholeOffer()
	g.waitForStreams(t, 1)

	g.show(frametest.Pilot())
	c.waitUntil("a pilot with the gear down", func(a answer) bool {
		return hasSignals(a, "gear", "pilot", "shields") && a.Values["ship"] == "Prospector" && a.Values["shields"] == "82%"
	}, "ship", "shields")
	g.show(frametest.OnFoot())
	c.waitUntil("on foot without a ship", func(a answer) bool {
		return hasSignals(a, "on_foot") && !hasSignals(a, "gear") && a.Values["ship"] == ""
	}, "ship")

	c.mustDo("action", pluginID, "gear")
	c.wantsPressedOnce(g, "v_toggle_landing_system")
	c.wantsCalmFlight(g)
	c.wantsEjectOnlyAfterHolding(g)
	c.wantsFailureOnTheButton(g)

	c.wantsCleanEnd()
	write(t, "a note", folder, "plugins", pluginID, "data", "note.txt")
	c.mustDo("on", pluginID)
	c.waitUntil("running after a new file in data", isRunning)
	g.waitForStreams(t, 2)

	c.wantsCleanEnd()
	started := c.countLogs(": started ")
	write(t, "a note", folder, "plugins", pluginID, "note.txt")
	if a := c.tell("on", pluginID); !strings.Contains(a.Error, "asks for consent again") {
		t.Errorf("after a new file beside the program: %q", a.Error)
	}
	if got := c.countLogs(": started "); got != started {
		t.Errorf("started %d times, want %d", got, started)
	}

	for _, word := range []string{"ignored", "left out", "refused", "dropped", "error output", "did not end within"} {
		if c.countLogs(word) != c.countLogsWithBoth(word, doesNotKnowFailed) {
			t.Errorf("Commander's log says %q", word)
		}
	}
}

func isRunning(a answer) bool { return a.Plugin.Status == "Running" }

func hasSignals(a answer, ids ...string) bool {
	return !slices.ContainsFunc(ids, func(id string) bool { return !slices.Contains(a.Signals, pluginID+"."+id) })
}

func (c *commander) countLogs(text string) (lines int) {
	for _, l := range c.logs() {
		if strings.Contains(l, text) {
			lines++
		}
	}
	return lines
}

func (c *commander) countLogsWithBoth(one, other string) (lines int) {
	for _, l := range c.logs() {
		if strings.Contains(l, one) && strings.Contains(l, other) {
			lines++
		}
	}
	return lines
}

func (c *commander) failures() (actions []string) {
	for _, e := range c.seen() {
		if e.Failed != "" {
			actions = append(actions, e.Failed)
		}
	}
	return actions
}

func (c *commander) wantsFailureOnTheButton(g *game) {
	c.t.Helper()
	if got := c.failures(); len(got) != 0 {
		c.t.Errorf("before an action failed, the buttons of %q show a failure", got)
	}
	g.AnswerTrigger(pb.TriggerGameActionStatus_TRIGGER_GAME_ACTION_STATUS_FAILED, nil)
	defer g.AnswerTrigger(pb.TriggerGameActionStatus_TRIGGER_GAME_ACTION_STATUS_OK, nil)
	var want []string
	for range 2 {
		c.mustDo("action", pluginID, "lights")
		want = append(want, "lights")
		c.waitUntil("a failed action", func(answer) bool {
			return len(c.failures()) == len(want) || c.countLogs(doesNotKnowFailed) == 1
		})
	}
	time.Sleep(time.Second)
	knows := c.countLogs(doesNotKnowFailed) == 0
	c.t.Logf("Commander knows failed actions: %v", knows)
	if !knows {
		return
	}
	if got := c.failures(); !slices.Equal(got, want) {
		c.t.Errorf("the buttons of %q show a failure, want %q", got, want)
	}
	if got := c.countLogs(`action "lights" failed: The game answered FAILED.`); got != len(want) {
		c.t.Errorf("Commander logged the reason %d times, want %d", got, len(want))
	}
}

func (c *commander) wantsWholeOffer() {
	c.t.Helper()
	offers := func(a answer) bool { return isRunning(a) && len(a.Plugin.Values) > 0 }
	p := c.waitUntil("running with its offer", offers).Plugin
	if p.Name != displayName {
		c.t.Errorf("name %q", p.Name)
	}
	c.canConfirm = slices.ContainsFunc(p.Actions, func(a protocol.Entry) bool { return a.Group != "" })
	c.t.Logf("Commander knows groups and confirmations: %v", c.canConfirm)
	want := catalog.New(texts.English()).Hello(nil)
	if c.canConfirm {
		want = catalog.New(texts.English()).Hello([]string{"confirm"})
	}
	c.wantsEntries("values", p.Values, want.Values)
	c.wantsEntries("actions", p.Actions, want.Actions)
	c.wantsEntries("signals", p.Signals, want.Signals)
}

func (c *commander) wantsEntries(kind string, got, want []protocol.Entry) {
	c.t.Helper()
	if len(got) != len(want) {
		c.t.Errorf("%d %s, want %d", len(got), kind, len(want))
		return
	}
	for i, w := range want {
		if !c.canConfirm {
			w = protocol.Entry{ID: w.ID, Name: w.Name}
		}
		if !reflect.DeepEqual(got[i], w) {
			c.t.Errorf("%s: %+v, want %+v", kind, got[i], w)
		}
	}
}

func (c *commander) wantsEjectOnlyAfterHolding(g *game) {
	c.t.Helper()
	before := g.Triggered()
	answered := c.tell("action", pluginID, "eject")
	if !c.canConfirm {
		c.waitUntil("refused by the plugin", func(answer) bool {
			return c.countLogs(`action "Eject" wasn't sent`) == 1
		})
	} else if answered.Error == "" {
		c.t.Error("Commander sent Eject after a tap")
	}
	time.Sleep(time.Second)
	if got := g.Triggered(); !slices.Equal(got, before) {
		c.t.Errorf("a tap on Eject: the game got %q, want %q", got, before)
	}
	if !c.canConfirm {
		return
	}
	c.mustDo("held", pluginID, "eject")
	c.wantsPressedOnce(g, append(before, "v_eject")...)
}

func (c *commander) wantsPressedOnce(g *game, actions ...string) {
	c.t.Helper()
	for deadline := time.Now().Add(patience); len(g.Triggered()) < len(actions) && time.Now().Before(deadline); {
		time.Sleep(10 * time.Millisecond)
	}
	time.Sleep(time.Second)
	if got := g.Triggered(); !slices.Equal(got, actions) {
		c.t.Errorf("the game got %q, want %q", got, actions)
	}
}

func (c *commander) wantsCalmFlight(g *game) {
	c.t.Helper()
	const flight, settle = 10 * time.Second, 2 * time.Second
	g.show(inFlight(0))
	time.Sleep(settle)
	before := len(c.seen())
	ticker := time.NewTicker(frameEvery)
	defer ticker.Stop()
	last := int(flight / frameEvery)
	for speed := 1; speed <= last; speed++ {
		g.show(inFlight(speed))
		<-ticker.C
	}
	var changes []int64
	for _, e := range c.seen()[before:] {
		if e.Changed {
			changes = append(changes, e.AtMs)
		}
	}
	busiest := mostWithinASecond(changes)
	c.t.Logf("%d frames in %v: %d calls of Commander's change callback, at most %d in one second", last, flight, len(changes), busiest)
	if busiest > maxChangesInSecond {
		c.t.Errorf("more than %d changes in one second, at %v ms", maxChangesInSecond, changes)
	}
	if len(changes) < int(flight/time.Second) {
		c.t.Errorf("only %d changes, so the flight was not shown", len(changes))
	}
	c.waitUntil("the last speed", func(a answer) bool { return a.Values["speed"] == "200 m/s" }, "speed")
}

func mostWithinASecond(atMs []int64) (most int) {
	for first := range atMs {
		n := 0
		for _, at := range atMs[first:] {
			if at-atMs[first] < 1000 {
				n++
			}
		}
		most = max(most, n)
	}
	return most
}

func (c *commander) wantsCleanEnd() {
	c.t.Helper()
	asked := time.Now()
	c.mustDo("off", pluginID)
	took := time.Since(asked).Round(time.Millisecond)
	a := c.shows("speed")
	c.t.Logf("the plugin ended within %v; a button with its speed then reads %q", took, a.Values["speed"])
	if a.Plugin.Status != "Off" || len(a.Signals) != 0 {
		c.t.Errorf("after switching off: status %q, signals %q", a.Plugin.Status, a.Signals)
	}
	if shown := strings.ReplaceAll(a.Values["speed"], "\n", " "); shown != displayName+" is off." {
		c.t.Errorf("after switching off a button reads %q", shown)
	}
}

func TestHostTakesOnlyATestsFolder(t *testing.T) {
	program := hostProgram(t)
	unmarked := t.TempDir()
	write(t, "", unmarked, "settings.toml")
	out, err := exec.Command(program, "-dir", unmarked).CombinedOutput()
	if err == nil || !strings.Contains(string(out), markerFile) {
		t.Errorf("ended with %v and wrote %q", err, out)
	}

	marked := newConfiguration(t, secret)
	c := startCommander(t, program, marked, "")
	if a := c.tell("loadlayout", unmarked); !strings.Contains(a.Error, markerFile) {
		t.Errorf("loadlayout of an unmarked folder: %q", a.Error)
	}
	c.mustDo("loadlayout", marked)
	write(t, "nonsense", marked, "devices", "displaypad", "profiles", "desktop.toml")
	if a := c.tell("loadlayout", marked); !strings.Contains(a.Error, "desktop.toml") {
		t.Errorf("loadlayout of a broken button file: %q", a.Error)
	}
}
