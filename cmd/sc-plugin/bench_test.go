package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Bananenbaas/commander-plugins/protocol"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/frametest"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/outbox"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
)

func startBench(b *testing.B) (r *rig, lines chan line) {
	r = newRig(b)
	lines = make(chan line, 1000)
	r.onLine = func(l line) { lines <- l }
	r.run()
	b.Cleanup(r.finish)
	r.hello()
	waitFor(b, lines, func(l line) bool { return l.kind == "log" && strings.HasPrefix(l.state, "connected") })
	waitForStream(b, r.game)
	return r, lines
}

func waitFor(b *testing.B, lines <-chan line, wanted func(line) bool) {
	b.Helper()
	limit := time.NewTimer(10 * time.Second)
	defer limit.Stop()
	for {
		select {
		case l := <-lines:
			if wanted(l) {
				return
			}
		case <-limit.C:
			b.Fatal("the line did not come")
		}
	}
}

func reportP99(b *testing.B, took []time.Duration) {
	slices.Sort(took)
	b.ReportMetric(float64(took[len(took)*99/100].Nanoseconds())/1000, "p99-µs")
}

func BenchmarkFrameToLine(b *testing.B) {
	r, lines := startBench(b)
	frames := []*pb.TelemetryStreamResponse{frametest.Pilot(), gearUp()}
	r.game.Send(frames[1])
	waitFor(b, lines, func(l line) bool { return l.id == "in_game" })
	var took []time.Duration
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		f := frametest.Seq(frames[i%2], uint64(i+2))
		sent := preciseNow()
		r.game.Send(f)
		waitFor(b, lines, func(l line) bool { return l.id == "gear" })
		took = append(took, preciseNow()-sent)
	}
	reportP99(b, took)
}

type nowhere struct{}

func (nowhere) Send([]protocol.Value, []protocol.Signal) error { return nil }
func (nowhere) Log(string) (bool, error)                       { return true, nil }

func BenchmarkUnchangedFrame(b *testing.B) {
	l := &loop{
		board:  catalog.New(),
		box:    outbox.New(nowhere{}),
		faults: newFaults("a frame", func(line string) { b.Error(line) }),
	}
	f := frametest.Pilot()
	l.showFrame(f)
	b.ReportAllocs()
	for b.Loop() {
		l.showFrame(f)
	}
}

func BenchmarkPressToCall(b *testing.B) {
	r, _ := startBench(b)
	called := make(chan time.Duration, 1)
	r.game.OnTrigger(func() { called <- preciseNow() })
	var took []time.Duration
	b.ReportAllocs()
	for b.Loop() {
		pressed := preciseNow()
		r.press("lights")
		took = append(took, <-called-pressed)
	}
	reportP99(b, took)
}
