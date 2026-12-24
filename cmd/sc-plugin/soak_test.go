package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/frametest"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/telemetry/telemetrytest"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/texts"
)

const (
	frameEvery     = 50 * time.Millisecond
	reconnectEvery = 10 * time.Minute
	pressEvery     = time.Minute
)

func TestSoak(t *testing.T) {
	hours := 1
	if set := os.Getenv("SC_SOAK"); set != "" {
		var err error
		if hours, err = strconv.Atoi(set); err != nil {
			t.Fatal(err)
		}
	}
	inBubble(t, func(t *testing.T, r *rig) {
		last := make(map[string]string)
		logsAfterList, lines := 0, 0
		r.onLine = func(l line) {
			r.mu.Lock()
			defer r.mu.Unlock()
			lines++
			if l.kind == "log" {
				if logsAfterList++; strings.HasPrefix(l.state, "game actions") {
					logsAfterList = 0
				}
				return
			}
			row := l.kind + " " + l.id
			if state, before := last[row]; before && state == l.state {
				t.Errorf("%v: %s repeats", l.at, l.raw)
			}
			last[row] = l.state
		}
		r.run()
		r.hello()
		r.at(time.Second)
		goroutines := runtime.NumGoroutine()

		end := time.Duration(hours) * time.Hour
		reconnects, presses := 0, 0
		for at := time.Second + frameEvery; at <= end; at += frameEvery {
			r.at(at)
			switch {
			case at%reconnectEvery == 0:
				reconnects++
				r.game.EndStream(nil)
				at += 10 * time.Second
				continue
			case at%pressEvery == 0:
				presses++
				r.press("lights")
			}
			r.send(soakFrame(at))
		}
		r.at(end + time.Second)
		r.mu.Lock()
		defer r.mu.Unlock()
		if after := runtime.NumGoroutine(); after > goroutines+2 {
			t.Errorf("%d goroutines, %d at the start", after, goroutines)
		}
		if most := 2*reconnects + 1; logsAfterList > most || logsAfterList < 3 {
			t.Errorf("%d log lines for %d reconnects", logsAfterList, reconnects)
		}
		if sent := len(r.game.Triggered()); sent != presses || presses == 0 {
			t.Errorf("%d actions for %d presses", sent, presses)
		}
		if seconds := int(end.Seconds()); lines < seconds || lines > 20*seconds {
			t.Errorf("%d lines in %d seconds", lines, seconds)
		}
	})
}

func soakFrame(at time.Duration) *pb.TelemetryStreamResponse {
	n := int(at / frameEvery)
	if n%6000 < 1000 {
		f := frametest.OnFoot()
		f.Actor.Vitals.Oxygen.Current = float32(100 - n%1000/10)
		return f
	}
	f := frametest.Pilot()
	if n%600 < 200 {
		f = gearUp()
		f.Actor.State.OperatorMode = pb.ActorOperatorMode_ACTOR_OPERATOR_MODE_MINING.Enum()
	}
	f.Vehicle.State.Flight.Instruments.Speed = float32(n % 300)
	f.Vehicle.State.Flight.Instruments.RadarAltitude = float32(n % 7000)
	f.Vehicle.State.Shields.Level = float32(n%2000) / 2000
	return f
}

func TestLinesPerSecondWhenEverythingChanges(t *testing.T) {
	const seconds, slowValues, framesPerWrite = 10, 29, 10
	connected(t, func(t *testing.T, r *rig) {
		start := time.Since(r.start)
		for step := range seconds * int(time.Second/frameEvery) {
			r.at(start + time.Duration(step)*frameEvery)
			r.send(frametest.EverythingChanging(step + step/framesPerWrite))
		}
		h := catalog.New(texts.English()).Hello(nil)
		slow := make(map[string]bool)
		for _, v := range h.Values[len(h.Values)-slowValues:] {
			slow[v.ID] = true
		}
		perSecond := make(map[string]int)
		values, slowOnes, signals := 0, 0, 0
		for _, l := range r.seen() {
			second := int((l.at - start) / time.Second)
			if l.at < start || l.kind == "log" {
				continue
			}
			perSecond[fmt.Sprint(second, " ", l.kind, " ", l.id)]++
			switch {
			case l.kind == "signal":
				signals++
			case slow[l.id]:
				slowOnes++
			default:
				values++
			}
		}
		t.Logf("lines a second: %d of values, %d of slow values, %d of signals", values/seconds, slowOnes/seconds, signals/seconds)
		for row, lines := range perSecond {
			_, id, _ := strings.Cut(row, " value ")
			if limit := 2; id != "" && (lines > limit || slow[id] && lines > 1) {
				t.Errorf("second %s: %d lines", row, lines)
			}
		}
		if values/seconds < 200 || slowOnes/seconds < 20 {
			t.Error("not everything changes")
		}
	})
}

var update = flag.Bool("update", false, "write the golden files of TestReplay")

func TestReplay(t *testing.T) {
	for _, name := range []string{"flight", "mining"} {
		t.Run(name, func(t *testing.T) {
			session := readSession(t, name)
			inBubble(t, func(t *testing.T, r *rig) {
				r.plays(session)
				compareWithGolden(t, name, r.seen())
				r.wantsTriggered()
			})
		})
	}
}

func (r *rig) plays(session []telemetrytest.Moment) {
	const gameStartsAt, connectsAt = 3 * time.Second, 5 * time.Second
	r.game.Stop()
	r.run()
	r.hello()
	r.at(gameStartsAt)
	r.game.Start()
	for _, s := range session {
		r.at(connectsAt + s.At)
		if s.GameIsOff() {
			r.game.Stop()
			continue
		}
		r.game.Send(s.Frame)
	}
	r.at(time.Since(r.start) + 2*time.Second)
}

func readSession(t *testing.T, name string) []telemetrytest.Moment {
	t.Helper()
	return readSessionFile(t, filepath.Join("testdata", "sessions", name+".jsonl"))
}

func readSessionFile(t *testing.T, path string) []telemetrytest.Moment {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	session, err := telemetrytest.ReadSession(file)
	if err != nil {
		t.Fatal(err)
	}
	if len(session) < 20 {
		t.Fatalf("%d frames in %s", len(session), path)
	}
	return session
}

func compareWithGolden(t *testing.T, name string, lines []line) {
	t.Helper()
	slices.SortStableFunc(lines, func(a, b line) int {
		if a.at != b.at || (a.kind == "log") == (b.kind == "log") {
			return int(a.at - b.at)
		}
		if a.kind == "log" {
			return 1
		}
		return -1
	})
	var got strings.Builder
	for _, l := range lines {
		if l.kind != "hello" {
			fmt.Fprintf(&got, "%6d %s\n", l.at.Milliseconds(), l.raw)
		}
	}
	path := filepath.Join("testdata", "sessions", name+".golden")
	if *update {
		if err := os.WriteFile(path, []byte(got.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	gotLines, wantLines := strings.Split(got.String(), "\n"), strings.Split(string(want), "\n")
	for i := range max(len(gotLines), len(wantLines)) {
		g, w := "", ""
		if i < len(gotLines) {
			g = gotLines[i]
		}
		if i < len(wantLines) {
			w = wantLines[i]
		}
		if g != w {
			t.Fatalf("line %d:\n got  %s\n want %s", i+1, g, w)
		}
	}
}
