package outbox

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/Bananenbaas/commander-plugins/protocol"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/catalog"
)

const (
	ValueGap           = 500 * time.Millisecond
	SlowValueGap       = 1 * time.Second
	maxWaitingLogs     = 98
	maxWaitingFailures = 100
)

type Writer interface {
	Send(values []protocol.Value, signals []protocol.Signal) error
	Fail(f protocol.Failure) error
	Log(line string) (sent bool, err error)
}

type Outbox struct {
	writer Writer
	filled chan struct{}

	mu          sync.Mutex
	signals     latest[protocol.Signal]
	values      paced
	slowValues  paced
	urgent      bool
	failures    []protocol.Failure
	logs        []string
	droppedLogs int
}

func New(w Writer) *Outbox {
	return &Outbox{
		writer:     w,
		filled:     make(chan struct{}, 1),
		signals:    newLatest(func(s protocol.Signal) string { return s.ID }),
		values:     newPaced(ValueGap),
		slowValues: newPaced(SlowValueGap),
	}
}

func (o *Outbox) Put(c catalog.Change) {
	if c.Empty() {
		return
	}
	defer o.wakeWriter()
	o.mu.Lock()
	defer o.mu.Unlock()
	for _, s := range c.Signals {
		o.signals.put(s)
	}
	for _, v := range c.Values {
		o.values.put(v)
	}
	for _, v := range c.SlowValues {
		o.slowValues.put(v)
	}
	o.urgent = o.urgent || c.Urgent
}

func (o *Outbox) Fail(f protocol.Failure) {
	defer o.wakeWriter()
	o.mu.Lock()
	defer o.mu.Unlock()
	if len(o.failures) == maxWaitingFailures {
		o.failures = slices.Delete(o.failures, 0, 1)
	}
	o.failures = append(o.failures, f)
}

func (o *Outbox) Log(line string) {
	defer o.wakeWriter()
	o.mu.Lock()
	defer o.mu.Unlock()
	if len(o.logs) == maxWaitingLogs {
		o.logs = slices.Delete(o.logs, 0, 1)
		o.droppedLogs++
	}
	o.logs = append(o.logs, line)
}

func (o *Outbox) wakeWriter() {
	select {
	case o.filled <- struct{}{}:
	default:
	}
}

func (o *Outbox) Run(ctx context.Context) error {
	valuesMayGo := time.NewTimer(ValueGap)
	defer valuesMayGo.Stop()
	for ctx.Err() == nil {
		wrote, err := o.write(o.takeState(false))
		if err != nil {
			return err
		}
		if wrote {
			continue
		}
		if gap, waiting := o.untilValuesMayGo(); waiting {
			valuesMayGo.Reset(gap)
		} else {
			valuesMayGo.Stop()
		}
		select {
		case <-ctx.Done():
		case <-o.filled:
		case <-valuesMayGo.C:
		}
	}
	return o.flush()
}

func (o *Outbox) flush() error {
	for {
		if wrote, err := o.write(o.takeState(true)); err != nil || !wrote {
			return err
		}
	}
}

func (o *Outbox) write(values []protocol.Value, signals []protocol.Signal) (wrote bool, err error) {
	if len(values)+len(signals) > 0 {
		return true, o.writer.Send(values, signals)
	}
	if f, waiting := o.takeFailure(); waiting {
		return true, o.writer.Fail(f)
	}
	if line, waiting := o.takeLog(); waiting {
		_, err := o.writer.Log(line)
		return true, err
	}
	return false, nil
}

func (o *Outbox) takeState(everything bool) (values []protocol.Value, signals []protocol.Signal) {
	o.mu.Lock()
	defer o.mu.Unlock()
	atOnce := everything || o.urgent
	o.urgent = false
	return append(o.values.take(atOnce), o.slowValues.take(atOnce)...), o.signals.take()
}

func (o *Outbox) untilValuesMayGo() (gap time.Duration, waiting bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	for _, p := range []*paced{&o.values, &o.slowValues} {
		if len(p.waiting) == 0 {
			continue
		}
		if left := p.gap - time.Since(p.takenAt); !waiting || left < gap {
			gap, waiting = left, true
		}
	}
	return gap, waiting
}

type paced struct {
	latest[protocol.Value]
	gap     time.Duration
	takenAt time.Time
}

func newPaced(gap time.Duration) paced {
	return paced{latest: newLatest(func(v protocol.Value) string { return v.ID }), gap: gap}
}

func (p *paced) take(atOnce bool) []protocol.Value {
	if len(p.waiting) == 0 || !atOnce && time.Since(p.takenAt) < p.gap {
		return nil
	}
	p.takenAt = time.Now()
	return p.latest.take()
}

func (o *Outbox) takeFailure() (f protocol.Failure, waiting bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if len(o.failures) == 0 {
		return protocol.Failure{}, false
	}
	f = o.failures[0]
	o.failures = slices.Delete(o.failures, 0, 1)
	return f, true
}

func (o *Outbox) takeLog() (line string, waiting bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	switch {
	case o.droppedLogs > 0:
		line = fmt.Sprintf("dropped %d log lines", o.droppedLogs)
		o.droppedLogs = 0
	case len(o.logs) > 0:
		line = o.logs[0]
		o.logs = slices.Delete(o.logs, 0, 1)
	default:
		return "", false
	}
	return line, true
}

type latest[T comparable] struct {
	id      func(T) string
	written map[string]T
	waiting []T
}

func newLatest[T comparable](id func(T) string) latest[T] {
	return latest[T]{id: id, written: make(map[string]T)}
}

func (l *latest[T]) put(newest T) {
	id := l.id(newest)
	l.waiting = slices.DeleteFunc(l.waiting, func(older T) bool { return l.id(older) == id })
	if written, known := l.written[id]; !known || written != newest {
		l.waiting = append(l.waiting, newest)
	}
}

func (l *latest[T]) take() []T {
	taken := l.waiting
	l.waiting = nil
	for _, t := range taken {
		l.written[l.id(t)] = t
	}
	return taken
}
