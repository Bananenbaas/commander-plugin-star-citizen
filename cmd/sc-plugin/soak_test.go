package main

import (
	"bufio"
	"encoding/json"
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

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/frametest"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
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

var update = flag.Bool("update", false, "write the golden files of TestReplay")

type recorded struct {
	Ms    int64
	Frame json.RawMessage
}

func TestReplay(t *testing.T) {
	const gameStartsAt, connectsAt = 3 * time.Second, 5 * time.Second
	for _, name := range []string{"flight", "mining"} {
		t.Run(name, func(t *testing.T) {
			session := readSession(t, name)
			inBubble(t, func(t *testing.T, r *rig) {
				r.game.Stop()
				r.run()
				r.hello()
				r.at(gameStartsAt)
				r.game.Start()
				for _, s := range session {
					r.at(connectsAt + time.Duration(s.Ms)*time.Millisecond)
					if s.Frame == nil {
						r.game.Stop()
						continue
					}
					f := &pb.TelemetryStreamResponse{}
					if err := protojson.Unmarshal(s.Frame, f); err != nil {
						t.Fatal(err)
					}
					r.game.Send(f)
				}
				r.at(time.Since(r.start) + 2*time.Second)
				compareWithGolden(t, name, r.seen())
				r.wantsTriggered()
			})
		})
	}
}

func readSession(t *testing.T, name string) []recorded {
	t.Helper()
	file, err := os.Open(filepath.Join("testdata", "sessions", name+".jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var session []recorded
	for scanner := bufio.NewScanner(file); scanner.Scan(); {
		var r recorded
		if err := json.Unmarshal(scanner.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		session = append(session, r)
	}
	if len(session) < 20 {
		t.Fatalf("%d frames in %s", len(session), name)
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
