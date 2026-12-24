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
	ValueGap       = 500 * time.Millisecond
	maxWaitingLogs = 200
)

type Writer interface {
	Send(values []protocol.Value, signals []protocol.Signal) error
	Log(line string) (sent bool, err error)
}

type Outbox struct {
	writer Writer
	filled chan struct{}

	mu          sync.Mutex
	signals     latest[protocol.Signal]
	values      latest[protocol.Value]
	urgent      bool
	logs        []string
	droppedLogs int
}

func New(w Writer) *Outbox {
	return &Outbox{
		writer:  w,
		filled:  make(chan struct{}, 1),
		signals: newLatest(func(s protocol.Signal) string { return s.ID }),
		values:  newLatest(func(v protocol.Value) string { return v.ID }),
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
	o.urgent = o.urgent || c.Urgent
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
	var valuesWrittenAt time.Time
	gapOver := time.NewTimer(ValueGap)
	defer gapOver.Stop()
	for ctx.Err() == nil {
		values, signals := o.takeState(time.Since(valuesWrittenAt) >= ValueGap)
		if len(values) > 0 {
			valuesWrittenAt = time.Now()
			gapOver.Reset(ValueGap)
		}
		wrote, err := o.write(values, signals)
		if err != nil {
			return err
		}
		if wrote {
			continue
		}
		select {
		case <-ctx.Done():
		case <-o.filled:
		case <-gapOver.C:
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
	if line, waiting := o.takeLog(); waiting {
		_, err := o.writer.Log(line)
		return true, err
	}
	return false, nil
}

func (o *Outbox) takeState(valuesMayGo bool) (values []protocol.Value, signals []protocol.Signal) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if valuesMayGo || o.urgent {
		values = o.values.take()
		o.urgent = false
	}
	return values, o.signals.take()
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
