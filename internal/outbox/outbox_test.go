package outbox

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Bananenbaas/commander-plugins/protocol"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog"
)

type rig struct {
	t      *testing.T
	box    *Outbox
	start  time.Time
	cancel context.CancelFunc
	ended  chan error

	mu      sync.Mutex
	writes  []string
	blocked chan struct{}
	err     error
}

func inBubble(t *testing.T, test func(t *testing.T, r *rig)) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		r := &rig{t: t, start: time.Now(), ended: make(chan error, 1)}
		r.box = New(r)
		ctx, cancel := context.WithCancel(t.Context())
		r.cancel = cancel
		go func() { r.ended <- r.box.Run(ctx) }()
		test(t, r)
		cancel()
	})
}

func (r *rig) Send(values []protocol.Value, signals []protocol.Signal) error {
	var parts []string
	for _, s := range signals {
		parts = append(parts, fmt.Sprintf("%s:%v", s.ID, s.On))
	}
	for _, v := range values {
		parts = append(parts, v.ID+"="+v.Text+v.Color)
	}
	return r.write(strings.Join(parts, " "))
}

func (r *rig) Log(line string) (bool, error) { return true, r.write("log " + line) }

func (r *rig) write(what string) error {
	r.mu.Lock()
	r.writes = append(r.writes, strings.TrimSpace(time.Since(r.start).String()+" "+what))
	blocked, err := r.blocked, r.err
	r.mu.Unlock()
	if blocked != nil {
		<-blocked
	}
	return err
}

func (r *rig) at(since time.Duration) {
	r.t.Helper()
	wait := since - time.Since(r.start)
	if wait < 0 {
		r.t.Fatalf("%v is in the past", since)
	}
	time.Sleep(wait)
	synctest.Wait()
}

func (r *rig) wants(want ...string) {
	r.t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()
	if !slices.Equal(r.writes, want) {
		r.t.Errorf("writes:\n got  %q\n want %q", r.writes, want)
	}
}

func (r *rig) speed(text string) { r.box.Put(speed(text)) }

func speed(text string) catalog.Change {
	return catalog.Change{Values: []protocol.Value{{ID: "speed", Text: text}}}
}

func gear(on bool) catalog.Change {
	return catalog.Change{Signals: []protocol.Signal{{ID: "gear", On: on}}}
}

func TestFirstValueAtOnce(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.at(time.Second)
		r.speed("1")
		r.at(time.Second)
		r.wants("1s speed=1")
		r.at(time.Second + ValueGap)
		r.speed("2")
		r.at(10 * time.Second)
		r.wants("1s speed=1", "1.5s speed=2")
	})
}

func TestValuesArePaced(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		for i := range 40 {
			r.at(time.Duration(i) * 50 * time.Millisecond)
			r.speed(fmt.Sprint(i))
		}
		r.at(10 * time.Second)
		if len(r.writes) > 5 {
			t.Errorf("%d writes, want at most 5", len(r.writes))
		}
		if last := r.writes[len(r.writes)-1]; last != "2s speed=39" {
			t.Errorf("last write %q", last)
		}
	})
}

func TestWaitingValuesGoTogether(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.speed("1")
		r.at(100 * time.Millisecond)
		r.box.Put(catalog.Change{Values: []protocol.Value{{ID: "fuel", Text: "74%"}, {ID: "speed", Text: "2"}}})
		r.at(200 * time.Millisecond)
		r.speed("3")
		r.at(time.Second)
		r.wants("0s speed=1", "500ms fuel=74% speed=3")
	})
}

func TestSignalsAtOnce(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		for i := range 40 {
			at := time.Duration(i) * 50 * time.Millisecond
			r.at(at)
			r.speed(fmt.Sprint(i))
			r.at(at + 20*time.Millisecond)
			r.box.Put(gear(i%2 == 0))
			synctest.Wait()
			want := fmt.Sprintf("%v gear:%v", at+20*time.Millisecond, i%2 == 0)
			if last := r.writes[len(r.writes)-1]; last != want {
				t.Fatalf("last write %q, want %q", last, want)
			}
		}
	})
}

func TestUrgentWritesValues(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.speed("1")
		r.at(100 * time.Millisecond)
		r.speed("2")
		r.at(200 * time.Millisecond)
		r.box.Put(catalog.Change{Values: []protocol.Value{{ID: "status", Text: "Offline"}}, Urgent: true})
		r.at(300 * time.Millisecond)
		r.speed("3")
		r.at(10 * time.Second)
		r.wants("0s speed=1", "200ms speed=2 status=Offline", "700ms speed=3")
	})
}

func TestNothingTwice(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.box.Put(catalog.Change{Values: speed("A").Values, Signals: gear(true).Signals})
		r.at(0)
		r.wants("0s gear:true speed=A")
		r.box.Put(gear(true))
		r.at(100 * time.Millisecond)
		r.speed("B")
		r.at(200 * time.Millisecond)
		r.speed("A")
		r.at(10 * time.Second)
		r.box.Put(catalog.Change{Values: []protocol.Value{{ID: "speed", Text: "A"}}, Urgent: true})
		r.at(20 * time.Second)
		r.wants("0s gear:true speed=A")
	})
}

func TestColorAloneIsAChange(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		for _, color := range []string{"#30E070", "#FF9000"} {
			r.box.Put(catalog.Change{Values: []protocol.Value{{ID: "hull", Text: "50%", Color: color}}})
			time.Sleep(time.Second)
		}
		r.wants("0s hull=50%#30E070", "1s hull=50%#FF9000")
	})
}

func TestSlowWriter(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.blocked = make(chan struct{})
		r.speed("first")
		r.at(0)
		for i := range 200 {
			r.at(time.Duration(i) * 50 * time.Millisecond)
			r.speed(fmt.Sprint(i))
			r.box.Put(gear(i%2 == 0))
			r.box.Log("line")
		}
		r.at(10 * time.Second)
		if took := time.Since(r.start); took != 10*time.Second {
			t.Errorf("Put or Log blocked: %v", took)
		}
		r.wants("0s speed=first")
		close(r.blocked)
		r.at(20 * time.Second)
		if got := r.writes[1]; got != "10s gear:false speed=199" {
			t.Errorf("after the wait: %q", got)
		}
		if logs := r.writes[2:]; len(logs) != 200 || logs[0] != "10s log line" {
			t.Errorf("%d log lines, first %q", len(logs), logs[0])
		}
	})
}

func TestWriteErrorEndsRun(t *testing.T) {
	broken := errors.New("broken")
	for name, put := range map[string]func(*Outbox){
		"state": func(o *Outbox) { o.Put(gear(true)) },
		"log":   func(o *Outbox) { o.Log("line") },
	} {
		t.Run(name, func(t *testing.T) {
			inBubble(t, func(t *testing.T, r *rig) {
				r.err = broken
				put(r.box)
				if err := <-r.ended; err != broken || time.Since(r.start) != 0 {
					t.Errorf("got %v after %v", err, time.Since(r.start))
				}
				put(r.box)
				if len(r.writes) != 1 {
					t.Errorf("writes %q", r.writes)
				}
			})
		})
	}
}

func TestLogsBackToBack(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.speed("1")
		r.at(100 * time.Millisecond)
		r.speed("2")
		r.box.Log("one")
		r.box.Log("two")
		r.box.Log("two")
		r.at(time.Second)
		r.wants("0s speed=1", "100ms log one", "100ms log two", "100ms log two", "500ms speed=2")
	})
}

func TestSignalDoesNotWaitForAllLogLines(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.blocked = make(chan struct{})
		for i := range 50 {
			r.box.Log(fmt.Sprint(i))
		}
		r.at(0)
		r.box.Put(gear(true))
		close(r.blocked)
		r.at(time.Second)
		if r.writes[1] != "0s gear:true" || len(r.writes) != 51 {
			t.Errorf("writes %q", r.writes)
		}
	})
}

func TestOldestLogLinesAreDropped(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.blocked = make(chan struct{})
		r.box.Log("first")
		r.at(0)
		for i := range 203 {
			r.box.Log(fmt.Sprint(i))
		}
		close(r.blocked)
		r.at(time.Second)
		if len(r.writes) != 202 {
			t.Fatalf("%d writes, want 202", len(r.writes))
		}
		got := []string{r.writes[0], r.writes[1], r.writes[2], r.writes[201]}
		want := []string{"0s log first", "0s log dropped 3 log lines", "0s log 3", "0s log 202"}
		if !slices.Equal(got, want) {
			t.Errorf("got %q, want %q", got, want)
		}
	})
}

func TestLastFlush(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.speed("1")
		r.at(100 * time.Millisecond)
		r.speed("2")
		r.at(100 * time.Millisecond)
		r.box.Log("bye")
		r.cancel()
		if err := <-r.ended; err != nil || time.Since(r.start) != 100*time.Millisecond {
			t.Errorf("got %v after %v", err, time.Since(r.start))
		}
		slices.Sort(r.writes)
		r.wants("0s speed=1", "100ms log bye", "100ms speed=2")
	})
}

func TestLastFlushReportsAWriteError(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.speed("1")
		r.at(100 * time.Millisecond)
		r.speed("2")
		r.at(100 * time.Millisecond)
		r.err = errors.New("broken")
		r.cancel()
		if err := <-r.ended; err != r.err {
			t.Errorf("got %v", err)
		}
	})
}
