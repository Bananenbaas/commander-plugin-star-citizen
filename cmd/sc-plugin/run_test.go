package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Bananenbaas/commander-plugins/protocol"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/frametest"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/passphrase"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/texts"
)

func TestHelloFirst(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.game.Stop()
		r.run()
		r.at(time.Hour)
		if len(r.seen()) != 0 {
			t.Errorf("before Commander's hello: %+v", r.seen())
		}
		r.writes(`{"pressed":{"value":"ship","button":"displaypad/sc/1"}}`)
		r.writes(`{"action":{"id":"gear"}}`)
		r.writes(`not JSON`)
		r.writes(`{"later":{}}`)
		r.at(2 * time.Hour)
		if len(r.seen()) != 0 {
			t.Errorf("before Commander's hello: %+v", r.seen())
		}
		r.hello()
		r.at(2 * time.Hour)

		lines := r.seen()
		var first struct{ Hello protocol.Hello }
		if err := json.Unmarshal([]byte(lines[0].raw), &first); err != nil {
			t.Fatal(err)
		}
		h := first.Hello
		if h.Protocol != 1 || len(h.Signals) != 32 || len(h.Values) != 180 || len(h.Actions) != 190 {
			t.Errorf("protocol %d, %d signals, %d values, %d actions", h.Protocol, len(h.Signals), len(h.Values), len(h.Actions))
		}
		for _, s := range h.Signals {
			r.wants("signal", s.ID, "2h0m0s false")
		}
		for _, v := range h.Values {
			text := ""
			if v.ID == "status" {
				text = "Offline"
			}
			r.wants("value", v.ID, "2h0m0s "+text)
			want := fmt.Sprintf(`{"value":{"id":%q,"text":%q}}`, v.ID, text)
			if !slices.ContainsFunc(lines, func(l line) bool { return l.raw == want }) {
				t.Errorf("%s is missing", want)
			}
		}
		r.same("log", r.logs(), []string{"2h0m0s SC Link dev", "2h0m0s waiting for the game (Unavailable)"})
	})
}

func TestNothingIsTouchedBeforeHello(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		touched := func(what string) { t.Errorf("%s before Commander's hello", what) }
		r.deps.candidates = func() ([]passphrase.Candidate, error) { touched("looked for a passphrase"); return nil, nil }
		r.deps.fileIgnored = func() bool { touched("read passphrase.txt"); return false }
		r.deps.dial = func(context.Context) (net.Conn, error) { touched("connected"); return nil, io.EOF }
		r.run()
		r.at(time.Hour)
	})
}

func TestSecondHelloChangesNothing(t *testing.T) {
	connected(t, func(t *testing.T, r *rig) {
		before := len(r.seen())
		r.hello()
		r.at(time.Minute)
		if after := len(r.seen()); after != before {
			t.Errorf("%d more lines", after-before)
		}
	})
}

func TestFramesBecomeSignals(t *testing.T) {
	connected(t, func(t *testing.T, r *rig) {
		r.send(frametest.Pilot())
		r.wants("signal", "gear", "0s false", "1s true")
		r.at(5 * time.Second)
		pilot := r.of("signal", "pilot")
		if len(pilot) != 2 || pilot[1] != "1.5s true" && pilot[1] != "1.6s true" {
			t.Errorf("pilot %q", pilot)
		}
	})
}

func TestLeavingShipClearsOnTheWire(t *testing.T) {
	for name, tt := range map[string]struct {
		leave  func(r *rig)
		status string
	}{
		"on foot":    {func(r *rig) { r.send(frametest.OnFoot()) }, "In game"},
		"game stops": {func(r *rig) { r.game.Stop() }, "Offline"},
	} {
		t.Run(name, func(t *testing.T) {
			connected(t, func(t *testing.T, r *rig) {
				r.send(frametest.Pilot())
				r.at(3 * time.Second)
				tt.leave(r)
				r.at(4 * time.Second)
				r.wants("value", "ship", "0s ", "1s Prospector", "3s ")
				r.wants("signal", "gear", "0s false", "1s true", "3s false")
				if !slices.ContainsFunc(r.seen(), func(l line) bool {
					return l.at == 3*time.Second && l.raw == `{"value":{"id":"ship","text":""}}`
				}) {
					t.Error("no empty ship on the wire")
				}
				if states := r.of("value", "status"); !strings.HasSuffix(states[len(states)-1], tt.status) {
					t.Errorf("status %q", states)
				}
			})
		})
	}
}

func TestValuesArePacedOnTheWire(t *testing.T) {
	connected(t, func(t *testing.T, r *rig) {
		for i := range 100 {
			f := frametest.Pilot()
			f.Vehicle.State.Flight.Instruments.Speed = float32(i + 1)
			r.at(time.Second + time.Duration(i)*50*time.Millisecond)
			r.send(f)
		}
		r.at(10 * time.Second)
		speeds := r.of("value", "speed")
		if len(speeds) > 13 || !strings.HasSuffix(speeds[len(speeds)-1], " 100 m/s") {
			t.Errorf("speeds %q", speeds)
		}
	})
}

func TestActionIsSent(t *testing.T) {
	connected(t, func(t *testing.T, r *rig) {
		r.press("gear")
		r.at(time.Second)
		r.wantsTriggered("v_toggle_landing_system")
		r.at(time.Minute)
		r.wantsTriggered("v_toggle_landing_system")
		r.wantsLogsAfterConnecting()
	})
}

func TestUnknownActionIsLogged(t *testing.T) {
	connected(t, func(t *testing.T, r *rig) {
		r.press("warp", "warp", "")
		r.at(time.Second)
		r.wantsTriggered()
		r.wantsLogsAfterConnecting(`1s unknown action "warp"`, `1s unknown action`)
	})
}

func TestActionsKeepOrder(t *testing.T) {
	connected(t, func(t *testing.T, r *rig) {
		var ids, want []string
		for _, i := range []int{7, 3, 5, 1, 0, 6, 2, 4} {
			ids = append(ids, catalog.Actions[i].ID)
			want = append(want, catalog.Actions[i].Game)
		}
		r.press(ids...)
		r.at(time.Second)
		r.wantsTriggered(want...)
	})
}

func nameOf(a catalog.Action) string { return texts.English().Actions[a.ID].Name }

func TestQueueIsBounded(t *testing.T) {
	connected(t, func(t *testing.T, r *rig) {
		r.send(frametest.Pilot())
		r.game.HangTrigger()
		var ids []string
		for i := range 64 {
			ids = append(ids, catalog.Actions[i%len(catalog.Actions)].ID)
		}
		r.press(ids...)
		r.at(1200 * time.Millisecond)
		r.send(gearUp())
		r.wants("signal", "gear", "0s false", "1s true", "1.2s false")
		r.at(time.Minute)
		r.wantsTriggered(catalog.Actions[0].Game)

		dropped := make(map[string]int)
		for _, l := range r.logs() {
			if name, ok := strings.CutSuffix(l, `" wasn't sent: the plugin couldn't handle the button press in time`); ok {
				_, name, _ = strings.Cut(name, `"`)
				dropped[name]++
			}
		}
		for _, a := range catalog.Actions[1:64] {
			if name := nameOf(a); dropped[name] != 1 {
				t.Errorf("%s: %d lines, want 1", name, dropped[name])
			}
		}
	})
}

func TestEightPressesCanWait(t *testing.T) {
	connected(t, func(t *testing.T, r *rig) {
		r.game.HangTrigger()
		r.press("gear")
		r.at(1800 * time.Millisecond)
		var waiting []string
		for _, a := range catalog.Actions[1:10] {
			waiting = append(waiting, a.ID)
		}
		r.press(waiting...)
		r.at(1800 * time.Millisecond)
		r.wantsLogsAfterConnecting(`1.8s action "` + nameOf(catalog.Actions[9]) + `" wasn't sent: the plugin couldn't handle the button press in time`)
		r.game.AnswerTrigger(pb.TriggerGameActionStatus_TRIGGER_GAME_ACTION_STATUS_OK, nil)
		r.at(time.Minute)
		var want []string
		for _, a := range catalog.Actions[:9] {
			want = append(want, a.Game)
		}
		r.wantsTriggered(want...)
	})
}

func TestOldPressIsDropped(t *testing.T) {
	connected(t, func(t *testing.T, r *rig) {
		r.game.HangTrigger()
		r.press("gear")
		r.at(1100 * time.Millisecond)
		r.press("lights")
		r.at(1600 * time.Millisecond)
		r.press("power")
		r.at(1700 * time.Millisecond)
		r.game.AnswerTrigger(pb.TriggerGameActionStatus_TRIGGER_GAME_ACTION_STATUS_OK, nil)
		r.at(time.Minute)
		r.wantsTriggered("v_toggle_landing_system", "v_power_toggle")
		r.wantsLogsAfterConnecting(`2s action "Landing gear: toggle": error DeadlineExceeded`, `2s action "Ship lights: toggle" wasn't sent: the plugin couldn't handle the button press in time`)
	})
}

func TestNoRetry(t *testing.T) {
	for name, tt := range map[string]struct {
		answer func(r *rig)
		line   string
	}{
		"timeout": {func(r *rig) { r.game.HangTrigger() }, `2s action "Landing gear: toggle": error DeadlineExceeded`},
		"RATE_LIMITED": {func(r *rig) {
			r.game.AnswerTrigger(pb.TriggerGameActionStatus_TRIGGER_GAME_ACTION_STATUS_RATE_LIMITED, nil)
		}, `1s action "Landing gear: toggle": the game answered RATE_LIMITED`},
		"FILTERED": {func(r *rig) {
			r.game.AnswerTrigger(pb.TriggerGameActionStatus_TRIGGER_GAME_ACTION_STATUS_FILTERED, nil)
		}, `1s action "Landing gear: toggle": the game answered FILTERED`},
		"unknown status": {func(r *rig) { r.game.AnswerTrigger(4711, nil) }, `1s action "Landing gear: toggle": the game answered 4711`},
		"unavailable": {func(r *rig) { r.game.AnswerTrigger(0, status.Error(codes.Unavailable, "text")) },
			`1s action "Landing gear: toggle" got no response: the game isn't connected`},
	} {
		t.Run(name, func(t *testing.T) {
			connected(t, func(t *testing.T, r *rig) {
				tt.answer(r)
				r.press("gear")
				r.at(time.Minute)
				r.wantsTriggered("v_toggle_landing_system")
				r.wantsLogsAfterConnecting(tt.line)
				r.press("gear")
				r.at(2 * time.Minute)
				r.wantsTriggered("v_toggle_landing_system", "v_toggle_landing_system")
				r.wantsLogsAfterConnecting(tt.line)
			})
		})
	}
}

func TestActionsOffIsExplained(t *testing.T) {
	connected(t, func(t *testing.T, r *rig) {
		r.game.AnswerTrigger(0, status.Error(codes.PermissionDenied, "text"))
		r.press("gear")
		r.press("gear", "lights")
		r.at(time.Second)
		r.wantsLogsAfterConnecting("1s switch on Game Telemetry Actions in the game's options")
	})
}

func TestActionThatIsNotOffered(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.game.Actions("v_lights")
		r.run()
		r.hello()
		r.at(time.Second)
		r.press("gear", "gear", "vtol")
		r.at(time.Second)
		r.wantsTriggered()
		r.wantsLogsAfterConnecting(
			`1s action "Landing gear: toggle" isn't available: this game version doesn't offer it, or Game Telemetry Actions is off`,
			`1s action "VTOL: toggle" isn't available: this game version doesn't offer it, or Game Telemetry Actions is off`)
	})
}

func TestReasonIsLoggedAgainAfterANewConnection(t *testing.T) {
	connected(t, func(t *testing.T, r *rig) {
		r.game.AnswerTrigger(pb.TriggerGameActionStatus_TRIGGER_GAME_ACTION_STATUS_FAILED, nil)
		r.send(frametest.Pilot())
		r.press("gear")
		r.at(10 * time.Second)
		r.send(frametest.Pilot())
		r.press("gear")
		r.at(11 * time.Second)
		r.game.EndStream(nil)
		r.at(20 * time.Second)
		r.press("gear", "gear")
		r.at(21 * time.Second)
		var failed []string
		for _, l := range r.logs() {
			if strings.HasSuffix(l, "FAILED") {
				failed = append(failed, l)
			}
		}
		r.same("failed", failed, []string{`1s action "Landing gear: toggle": the game answered FAILED`, `20s action "Landing gear: toggle": the game answered FAILED`})
		afterStarting := slices.DeleteFunc(r.of("value", "status"), func(s string) bool {
			return strings.HasPrefix(s, "0s ") || strings.HasSuffix(s, " Connected")
		})
		r.same("status", afterStarting, []string{"1s In game", "6s No data", "10s In game", "11s Offline"})
	})
}

func TestActionWhileOffline(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.game.Stop()
		r.run()
		r.hello()
		r.at(time.Second)
		r.press("gear")
		r.press("gear")
		r.at(2 * time.Second)
		r.same("log", r.logs(), []string{
			"0s SC Link dev",
			"0s waiting for the game (Unavailable)",
			`1s action "Landing gear: toggle" got no response: the game isn't connected`,
		})
		r.game.Start()
		for i := range 60 {
			r.at(10*time.Second + time.Duration(i)*time.Second)
			r.send(frametest.Pilot())
		}
		r.wants("signal", "gear", "0s false", "10s true")
		r.wantsTriggered()
	})
}

func TestNoActionWithoutPress(t *testing.T) {
	connected(t, func(t *testing.T, r *rig) {
		at := time.Second
		for range 2 {
			for _, f := range framesThatChangeEveryRow() {
				r.send(f)
				at += 700 * time.Millisecond
				r.at(at)
			}
		}
		last := frametest.Pilot()
		last.Vehicle.State.Flight.Instruments.Speed = 77
		r.send(last)
		r.at(at + time.Second)
		changes := make(map[string]map[string]bool)
		for _, l := range r.seen() {
			row := l.kind + " " + l.id
			if changes[row] == nil {
				changes[row] = make(map[string]bool)
			}
			changes[row][l.state] = true
		}
		h := catalog.New(texts.English()).Hello(nil)
		for _, s := range h.Signals {
			if len(changes["signal "+s.ID]) != 2 {
				t.Errorf("signal %s never changed", s.ID)
			}
		}
		for _, v := range h.Values {
			if len(changes["value "+v.ID]) < 2 {
				t.Errorf("value %s never changed", v.ID)
			}
		}
		if speeds := r.of("value", "speed"); !strings.HasSuffix(speeds[len(speeds)-1], " 77 m/s") {
			t.Errorf("last speed %q", speeds[len(speeds)-1])
		}
		r.wantsTriggered()
		r.press("lights")
		r.at(2 * time.Minute)
		r.wantsTriggered("v_lights")
	})
}

func framesThatChangeEveryRow() []*pb.TelemetryStreamResponse {
	seat := func(role pb.ActorCrewRole, mode pb.ActorOperatorMode) *pb.TelemetryStreamResponse {
		f := frametest.Pilot()
		f.Actor.State.CrewRole = role
		f.Actor.State.OperatorMode = mode.Enum()
		return f
	}
	const (
		pilot    = pb.ActorCrewRole_ACTOR_CREW_ROLE_PILOT
		flight   = pb.ActorOperatorMode_ACTOR_OPERATOR_MODE_FLIGHT
		deployed = pb.VehicleComponentDeploymentState_VEHICLE_COMPONENT_DEPLOYMENT_STATE_DEPLOYED
		minor    = pb.VehicleAnnunciator_ANNUNCIATOR_STATE_MINOR_ON
		major    = pb.VehicleAnnunciator_ANNUNCIATOR_STATE_MAJOR_ON
	)
	traveling := gearUp()
	ship := traveling.Vehicle.State
	ship.LightsEnabled = true
	ship.Power.Weapons = true
	ship.Flight.State.Vtol = deployed.Enum()
	ship.Flight.Settings.IfcsCoupled.Active = false
	ship.Flight.Settings.IfcsCruiseMode.Active = true
	ship.MasterMode.Mode = pb.VehicleMasterMode_VEHICLE_MASTER_MODE_NAVIGATION
	ship.QuantumTravel.State = pb.QuantumTravelState_QUANTUM_TRAVEL_STATE_TRAVELING
	eta := float32(42)
	ship.QuantumTravel.EtaSeconds = &eta
	ship.Doors.LockState = pb.VehicleDoorState_DOOR_LOCK_STATE_LOCKED
	ship.Annunciators.Misl = minor
	ship.Annunciators.Shld = major
	ship.Flight.Instruments.HydrogenFuel = 0.1

	outlaw := frametest.OnFoot()
	outlaw.Actor.State.CrimeStat = 2
	outlaw.Actor.State.Location.ArmisticeZone = true
	outlaw.Actor.Vitals.Oxygen.Current = 10

	downed := frametest.OnFoot()
	downed.Actor.Vitals.Health.Current = 0
	dead := frametest.OnFoot()
	dead.Actor.Vitals.Health.Current = 0
	dead.Events = &pb.EventsFrame{Events: []*pb.GameEvent{{Type: pb.GameEvent_GAME_EVENT_TYPE_ACTOR_DEAD}}}

	return []*pb.TelemetryStreamResponse{
		frametest.EverythingChanging(0), frametest.EverythingChanging(1),
		frametest.Menu(),
		frametest.Loading(),
		frametest.OnFoot(),
		frametest.Pilot(),
		traveling,
		seat(pilot, pb.ActorOperatorMode_ACTOR_OPERATOR_MODE_MINING),
		seat(pilot, pb.ActorOperatorMode_ACTOR_OPERATOR_MODE_SALVAGE),
		seat(pilot, pb.ActorOperatorMode_ACTOR_OPERATOR_MODE_SCANNING),
		seat(pb.ActorCrewRole_ACTOR_CREW_ROLE_GUNNER, flight),
		seat(pb.ActorCrewRole_ACTOR_CREW_ROLE_CREW, flight),
		outlaw,
		downed,
		dead,
		frametest.Menu(),
	}
}

func TestNoSecrets(t *testing.T) {
	const first, second = "hunter2-first", "hunter2-second"
	inBubble(t, func(t *testing.T, r *rig) {
		echo := status.Error(codes.Internal, "Bearer "+first+" "+second+" TestPilot Area18")
		flying := func() *pb.TelemetryStreamResponse {
			f := frametest.Pilot()
			f.Actor.State.PlayerName = "TestPilot"
			f.Actor.State.Location.Hierarchy = append(f.Actor.State.Location.Hierarchy, &pb.LocationName{Id: "a18", DisplayName: "Area18"})
			return f
		}
		r.game.Accept(first)
		r.offers(first)
		r.run()
		r.hello()
		r.at(time.Second)
		r.send(flying())
		r.at(2 * time.Second)
		r.game.AnswerTrigger(0, echo)
		r.press("gear")
		r.at(3 * time.Second)
		r.game.Accept(second)
		r.game.EndStream(status.Error(codes.Unauthenticated, "Bearer "+first))
		r.at(30 * time.Second)
		r.offers(second)
		r.at(60 * time.Second)
		r.send(flying())
		r.press("gear")
		r.game.AnswerList(echo)
		r.game.EndStream(echo)
		r.at(200 * time.Second)
		r.game.Stop()
		r.at(300 * time.Second)

		logs := r.logs()
		if len(logs) < 4 {
			t.Errorf("only %d log lines", len(logs))
		}
		for _, l := range r.seen() {
			if strings.Contains(l.raw, "hunter2") {
				t.Errorf("the passphrase is in %s", l.raw)
			}
			if l.kind == "log" && (strings.Contains(l.raw, "TestPilot") || strings.Contains(l.raw, "Area18")) {
				t.Errorf("a private name is in %s", l.raw)
			}
		}
		if locations := r.of("value", "location"); len(locations) < 2 || locations[1] != "1s Area18" {
			t.Errorf("locations %q", locations)
		}
		if states := strings.Join(r.of("value", "status"), ","); !strings.Contains(states, "Wrong passphrase") {
			t.Errorf("status %q", states)
		}
	})
}

func TestActionHasOneSecond(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.game.Actions("v_lights")
		r.run()
		r.hello()
		r.at(time.Second)
		r.game.Actions(ourGameActions()...)
		r.game.DelayList(1500 * time.Millisecond)
		r.press("gear")
		r.at(time.Minute)
		r.wantsTriggered()
		r.wantsLogsAfterConnecting(`2s action "Landing gear: toggle": error DeadlineExceeded`)
	})
}

func TestShippedProgramHasNoTestCode(t *testing.T) {
	list := exec.Command("go", "list", "-deps", ".")
	list.Env = append(os.Environ(), "GOOS=windows", "GOARCH=amd64")
	out, err := list.Output()
	if err != nil {
		t.Fatal(err)
	}
	packages := strings.Fields(string(out))
	if len(packages) < 100 {
		t.Fatalf("only %d packages", len(packages))
	}
	for _, p := range packages {
		if p == "testing" || strings.HasSuffix(p, "/telemetrytest") || strings.HasSuffix(p, "/frametest") {
			t.Errorf("the program holds %s", p)
		}
	}
}

func TestActionListFits(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		names := []string{"v_lights"}
		for i := range 199 {
			names = append(names, fmt.Sprintf("v_made_up_action_%03d", i))
		}
		r.game.Actions(names...)
		r.run()
		r.hello()
		r.at(time.Second)
		r.game.EndStream(nil)
		r.at(time.Minute)

		var listed, missing []string
		lists := 0
		lines := r.seen()
		for i, l := range lines {
			if l.kind != "log" {
				continue
			}
			if len(l.state) > protocol.MaxLogText {
				t.Errorf("%d characters: %q", len(l.state), l.state)
			}
			switch prefix, rest, _ := strings.Cut(l.state, ": "); {
			case strings.HasPrefix(prefix, "game actions "):
				lists++
				listed = append(listed, strings.Split(rest, ", ")...)
			case prefix == "game actions":
				offered, theirs, _ := strings.Cut(rest, "; not offered: ")
				if offered != "the game offers 200" {
					t.Errorf("%q", l.state)
				}
				missing = append(missing, strings.Split(theirs, ", ")...)
				if next := lines[i+1]; next.kind == "log" && strings.HasPrefix(next.state, "connected") != (len(missing) == len(catalog.Actions)-1) {
					t.Errorf("after %d missing names: %q", len(missing), next.state)
				}
			}
		}
		r.same("listed", listed, names)
		r.same("missing", missing, slices.DeleteFunc(ourGameActions(), func(n string) bool { return n == "v_lights" }))
		if first := fmt.Sprintf("game actions 1/%d: v_lights, ", lists); !slices.ContainsFunc(lines, func(l line) bool {
			return strings.HasPrefix(l.state, first)
		}) {
			t.Errorf("no line starts with %q", first)
		}
	})
}

func TestActionList(t *testing.T) {
	many := make([]string, 200_000)
	for i := range many {
		many[i] = fmt.Sprintf("v_%062d", i)
	}
	lines := actionListLines(many)
	if len(lines) > 90 || !strings.HasPrefix(lines[39], "game actions 40/40: v_") ||
		!strings.HasPrefix(lines[40], "game actions: the game offers 200000; not offered: v_toggle_landing_system, ") {
		t.Errorf("%d lines: %q", len(lines), lines)
	}
	complete := actionListLines(ourGameActions())
	if last := complete[len(complete)-1]; last != "game actions: the game offers 193; not offered: none" {
		t.Errorf("last line %q", last)
	}
}

func TestEmptyActionListDoesNotCount(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.game.Actions()
		r.run()
		r.hello()
		r.at(time.Second)
		r.wantsLogsAfterConnecting()
		if before := len(r.of("log", "")); before != 2 {
			t.Errorf("%d log lines", before)
		}
		r.game.Actions("v_lights")
		r.game.EndStream(nil)
		r.at(time.Minute)
		if !slices.Contains(r.of("log", ""), "6s game actions 1/1: v_lights") {
			t.Errorf("log %q", r.of("log", ""))
		}
	})
}

func TestIgnoredPassphraseFileIsLogged(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.answersLooksWith(nil, passphrase.ErrNoGame)
		r.deps.fileIgnored = func() bool {
			since := time.Since(r.start)
			return since > 7*time.Second && since < 30*time.Second || since > 60*time.Second
		}
		r.run()
		r.hello()
		r.at(time.Hour)
		const ignored = "passphrase.txt is ignored: it must contain one line of up to 128 characters, with only English letters, digits, spaces or common symbols"
		r.same("log", r.logs(), []string{
			"0s SC Link dev", "0s waiting for the game", "10s " + ignored, "1m5s " + ignored,
		})
	})
}

func TestPathOfTheGameIsNotLogged(t *testing.T) {
	const folder = "Somebody"
	for name, prepare := range map[string]func(t *testing.T, exe string){
		"no such folder": func(*testing.T, string) {},
		"no passphrase": func(t *testing.T, exe string) {
			client := filepath.Join(filepath.Dir(filepath.Dir(exe)), "USER", "Client", "0")
			if err := os.MkdirAll(client, 0o755); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			exe := filepath.Join(t.TempDir(), folder, "LIVE", "Bin64", "StarCitizen.exe")
			prepare(t, exe)
			search := &passphraseSearch{
				pluginDir:   filepath.Join(t.TempDir(), folder),
				runningGame: func() passphrase.Game { return passphrase.Game{Running: true, Exe: exe} },
			}
			inBubble(t, func(t *testing.T, r *rig) {
				dial := r.deps.dial
				r.deps = shipped(search)
				r.deps.dial = dial
				r.run()
				r.hello()
				r.at(time.Minute)
				if logs := r.logs(); len(logs) < 2 || !strings.Contains(logs[1], "no passphrase found") {
					t.Errorf("log %q", logs)
				}
				for _, l := range r.seen() {
					if strings.Contains(l.raw, folder) || strings.Contains(l.raw, "Bin64") {
						t.Errorf("a path is in %s", l.raw)
					}
				}
			})
		})
	}
}

func TestPanicIsContained(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		frames := 0
		r.deps.onFrame = func(*pb.TelemetryStreamResponse) {
			if frames++; frames <= 2 {
				panic(errors.New("secret text"))
			}
		}
		r.run()
		r.hello()
		r.at(time.Second)
		r.send(frametest.Pilot())
		r.send(frametest.Pilot())
		r.wants("signal", "gear", "0s false")
		r.at(2 * time.Second)
		r.send(frametest.Pilot())
		r.wants("signal", "gear", "0s false", "2s true")
		logs := r.logs()
		if len(logs) != 3 || !regexp.MustCompile(`^1s error in a frame: \*errors\.errorString at cmd/sc-plugin\.TestPanicIsContained\.[\w.]+:\d+$`).MatchString(logs[2]) {
			t.Errorf("log %q", logs)
		}
	})
}

func TestCallbacksReturnWhenTheProgramEnds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		returned := make(chan struct{})
		go func() {
			handOver(ctx, make(chan int), 1)
			close(returned)
		}()
		time.Sleep(time.Hour)
		cancel()
		<-returned
	})
}

type slowOutput struct {
	mu   sync.Mutex
	text strings.Builder
}

func (s *slowOutput) Write(p []byte) (int, error) {
	time.Sleep(20 * time.Millisecond)
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.text.Write(p)
}

func TestWhatWaitsIsWrittenBeforeTheEnd(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		out := &slowOutput{}
		var atTheEnd string
		go func() {
			err := run(context.Background(), r.inRead, out, r.deps)
			out.mu.Lock()
			atTheEnd = out.text.String()
			out.mu.Unlock()
			r.ended <- err
		}()
		r.hello()
		r.at(2 * time.Second)
		r.send(frametest.OnFoot())
		r.at(2100 * time.Millisecond)
		rich := frametest.OnFoot()
		rich.Actor.State.UecBalance = 42
		r.send(rich)
		r.in.Close()
		if err := r.wantsEnd(time.Now()); err != nil {
			t.Error(err)
		}
		if !strings.Contains(atTheEnd, `{"value":{"id":"credits","text":"42"}}`) {
			t.Error("the last value was not written")
		}
		r.ended <- nil
	})
}

func TestEnds(t *testing.T) {
	broken := errors.New("broken")
	for name, tt := range map[string]struct {
		prepare    func(r *rig)
		reads      func(r *rig)
		during     func(r *rig)
		stop       func(r *rig)
		noHello    bool
		wantsError bool
		isBlocked  bool
	}{
		"before hello": {noHello: true},
		"offline":      {prepare: func(r *rig) { r.game.Stop() }},
		"waiting":      {prepare: func(r *rig) { r.game.Accept("another") }},
		"looking hangs": {prepare: func(r *rig) {
			released := make(chan struct{})
			r.t.Cleanup(func() { close(released) })
			r.deps.candidates = func() ([]passphrase.Candidate, error) { <-released; return nil, nil }
		}},
		"game reads nothing": {prepare: func(r *rig) {
			r.deps.dial = func(context.Context) (net.Conn, error) { ours, _ := net.Pipe(); return ours, nil }
		}},
		"streaming":       {during: func(r *rig) { r.send(frametest.Pilot()) }},
		"trigger hanging": {during: func(r *rig) { r.game.HangTrigger(); r.press("gear", "lights") }},
		"output never read": {
			reads: func(*rig) {}, isBlocked: true,
			during: func(r *rig) {
				r.game.Send(frametest.Pilot())
				r.press("gear", "nothing")
			},
		},
		"output broken after 10 lines": {
			reads: func(r *rig) {
				seen := 0
				r.onLine = func(line) {
					if seen++; seen == 10 {
						r.out.CloseWithError(broken)
					}
				}
				r.readLines()
			},
			stop: func(*rig) {}, wantsError: true,
		},
		"read error": {stop: func(r *rig) { r.in.CloseWithError(broken) }, wantsError: true},
	} {
		t.Run(name, func(t *testing.T) {
			inBubble(t, func(t *testing.T, r *rig) {
				if tt.prepare != nil {
					tt.prepare(r)
				}
				r.runOnly()
				if tt.reads == nil {
					tt.reads = (*rig).readLines
				}
				go tt.reads(r)
				started := time.Now()
				if !tt.noHello {
					r.hello()
				}
				if tt.stop == nil {
					r.at(1500 * time.Millisecond)
					if tt.during != nil {
						tt.during(r)
					}
					r.at(1600 * time.Millisecond)
					tt.stop = func(r *rig) { r.in.Close() }
					started = time.Now()
				}
				tt.stop(r)
				err := r.wantsEnd(started)
				if took := time.Since(started); tt.isBlocked && took < endLimit {
					t.Errorf("ended after %v, so the output was not blocked", took)
				}
				if tt.wantsError && !errors.Is(err, broken) || !tt.wantsError && err != nil {
					t.Errorf("got %v", err)
				}
				r.ended <- nil
			})
		})
	}
}
