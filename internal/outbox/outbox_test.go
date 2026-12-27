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

func (r *rig) Fail(f protocol.Failure) error { return r.write("failed " + f.ID + " " + f.Reason) }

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
	if got := r.written(); !slices.Equal(got, want) {
		r.t.Errorf("writes:\n got  %q\n want %q", got, want)
	}
}

func (r *rig) written() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.writes)
}

func (r *rig) lastWrite() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.writes[len(r.writes)-1]
}

func (r *rig) block() (unblock func()) {
	r.mu.Lock()
	defer r.mu.Unlock()
	blocked := make(chan struct{})
	r.blocked = blocked
	return func() { close(blocked) }
}

func (r *rig) fail(err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.err = err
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
		if n := len(r.written()); n > 5 {
			t.Errorf("%d writes, want at most 5", n)
		}
		if last := r.lastWrite(); last != "2s speed=39" {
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
			if last := r.lastWrite(); last != want {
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
		unblock := r.block()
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
		unblock()
		r.at(20 * time.Second)
		written := r.written()
		if got := written[1]; got != "10s gear:false speed=199" {
			t.Errorf("after the wait: %q", got)
		}
		if logs := written[2:]; len(logs) != maxWaitingLogs+1 || logs[1] != "10s log line" {
			t.Errorf("%d log lines: %q", len(logs), logs)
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
				r.fail(broken)
				put(r.box)
				if err := <-r.ended; err != broken || time.Since(r.start) != 0 {
					t.Errorf("got %v after %v", err, time.Since(r.start))
				}
				put(r.box)
				if written := r.written(); len(written) != 1 {
					t.Errorf("writes %q", written)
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
		unblock := r.block()
		for i := range 50 {
			r.box.Log(fmt.Sprint(i))
		}
		r.at(0)
		r.box.Put(gear(true))
		unblock()
		r.at(time.Second)
		if written := r.written(); written[1] != "0s gear:true" || len(written) != 51 {
			t.Errorf("writes %q", written)
		}
	})
}

func TestFailedActionGoesBeforeTheLogLinesAndAfterASignal(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		unblock := r.block()
		for i := range 50 {
			r.box.Log(fmt.Sprint(i))
		}
		r.at(0)
		r.box.Fail(protocol.Failure{ID: "gear", Reason: "one"})
		r.box.Fail(protocol.Failure{ID: "gear", Reason: "one"})
		r.box.Put(gear(true))
		unblock()
		r.at(time.Second)
		written := r.written()
		if want := []string{"0s gear:true", "0s failed gear one", "0s failed gear one", "0s log 1"}; !slices.Equal(written[1:5], want) {
			t.Errorf("writes %q, want %q", written[1:5], want)
		}
	})
}

func TestOldestFailedActionsAreDropped(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		unblock := r.block()
		r.box.Log("first")
		r.at(0)
		for i := range maxWaitingFailures + 3 {
			r.box.Fail(protocol.Failure{ID: "gear", Reason: fmt.Sprint(i)})
		}
		unblock()
		r.at(time.Second)
		written := r.written()
		if len(written) != maxWaitingFailures+1 || written[1] != "0s failed gear 3" {
			t.Errorf("%d writes: %q", len(written), written)
		}
	})
}

func TestOldestLogLinesAreDropped(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		unblock := r.block()
		r.box.Log("first")
		r.at(0)
		for i := range maxWaitingLogs + 3 {
			r.box.Log(fmt.Sprint(i))
		}
		unblock()
		r.at(time.Second)
		written := r.written()
		if len(written) != maxWaitingLogs+2 {
			t.Fatalf("%d writes, want %d", len(written), maxWaitingLogs+2)
		}
		got := append(written[:3:3], r.lastWrite())
		want := []string{"0s log first", "0s log dropped 3 log lines", "0s log 3", fmt.Sprintf("0s log %d", maxWaitingLogs+2)}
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
		r.box.Fail(protocol.Failure{ID: "gear"})
		r.cancel()
		if err := <-r.ended; err != nil || time.Since(r.start) != 100*time.Millisecond {
			t.Errorf("got %v after %v", err, time.Since(r.start))
		}
		written := r.written()
		slices.Sort(written)
		if want := []string{"0s speed=1", "100ms failed gear", "100ms log bye", "100ms speed=2"}; !slices.Equal(written, want) {
			t.Errorf("writes %q, want %q", written, want)
		}
	})
}

func TestLastFlushReportsAWriteError(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.speed("1")
		r.at(100 * time.Millisecond)
		r.speed("2")
		r.at(100 * time.Millisecond)
		broken := errors.New("broken")
		r.fail(broken)
		r.cancel()
		if err := <-r.ended; err != broken {
			t.Errorf("got %v", err)
		}
	})
}

type blockedOutput struct {
	unblocked chan struct{}

	mu   sync.Mutex
	text strings.Builder
}

func (b *blockedOutput) Write(p []byte) (int, error) {
	<-b.unblocked
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.text.Write(p)
}

func TestNewestLogLineIsWrittenAfterALongBlock(t *testing.T) {
	for name, first := range map[string]func(*Outbox){
		"blocked in a value":    func(o *Outbox) { o.Put(speed("1")) },
		"blocked in a log line": func(o *Outbox) { o.Log("first") },
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				out := &blockedOutput{unblocked: make(chan struct{})}
				box := New(protocol.New(strings.NewReader(""), out))
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				go box.Run(ctx)
				first(box)
				synctest.Wait()
				for i := range 1000 {
					box.Log(fmt.Sprintf("line %d", i))
				}
				close(out.unblocked)
				time.Sleep(time.Second)
				out.mu.Lock()
				defer out.mu.Unlock()
				text := out.text.String()
				if !strings.HasSuffix(text, "{\"log\":\"line 999\"}\n") || !strings.Contains(text, fmt.Sprintf("dropped %d log lines", 1000-maxWaitingLogs)) {
					t.Errorf("last written: %s", text[len(text)-60:])
				}
			})
		})
	}
}

func fps(text string) catalog.Change {
	return catalog.Change{SlowValues: []protocol.Value{{ID: "fps", Text: text}}}
}

func TestSlowValuesAreWrittenOnceASecond(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		for i := range 50 {
			r.at(time.Duration(i) * 50 * time.Millisecond)
			both := fps(fmt.Sprint(i))
			both.Values = speed(fmt.Sprint(i)).Values
			r.box.Put(both)
		}
		r.at(time.Minute)
		r.wants("0s speed=0 fps=0", "500ms speed=9", "1s speed=19 fps=19", "1.5s speed=29", "2s speed=39 fps=39", "2.5s speed=49", "3s fps=49")
	})
}

func TestALostConnectionClearsSlowValuesAtOnce(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		r.box.Put(fps("72"))
		r.at(100 * time.Millisecond)
		cleared := fps("")
		cleared.Values = []protocol.Value{{ID: "status", Text: "Offline"}}
		cleared.Urgent = true
		r.box.Put(cleared)
		r.at(time.Minute)
		r.wants("0s fps=72", "100ms status=Offline fps=")
	})
}
