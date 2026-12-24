package catalog

import (
	"time"

	"github.com/Bananenbaas/commander-plugins/protocol"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
)

const situationHold = 500 * time.Millisecond

type Link int

const (
	LinkOffline Link = iota
	LinkConnected
	LinkNoPassphrase
	LinkWrongPassphrase
	LinkStale
)

func (l Link) status() string {
	switch l {
	case LinkConnected:
		return "Connected"
	case LinkNoPassphrase:
		return "No passphrase"
	case LinkWrongPassphrase:
		return "Wrong passphrase"
	case LinkStale:
		return "No data"
	}
	return "Offline"
}

type Change struct {
	Values  []protocol.Value
	Signals []protocol.Signal
	Urgent  bool
}

func (c Change) Empty() bool { return len(c.Values) == 0 && len(c.Signals) == 0 }

type Catalog struct {
	view      view
	kept      kept
	situation switcher
	sent      *snapshot
}

func New() *Catalog { return &Catalog{view: view{status: LinkOffline.status()}} }

func (c *Catalog) Hello() protocol.Hello {
	var h protocol.Hello
	for _, s := range situations {
		h.Signals = append(h.Signals, protocol.Entry{ID: s.id, Name: s.name})
	}
	for _, s := range signals {
		h.Signals = append(h.Signals, protocol.Entry{ID: s.id, Name: s.name})
	}
	for _, v := range values {
		h.Values = append(h.Values, protocol.Entry{ID: v.id, Name: v.name})
	}
	for _, a := range Actions {
		h.Actions = append(h.Actions, protocol.Entry{ID: a.ID, Name: a.Name})
	}
	return h
}

func (c *Catalog) Frame(f *pb.TelemetryStreamResponse, now time.Time) Change {
	next := *c
	change := next.show(f, now)
	*c = next
	return change
}

func (c *Catalog) show(f *pb.TelemetryStreamResponse, now time.Time) Change {
	c.view = look(f)
	c.kept.update(f, c.view.ship)
	c.view.kept = c.kept
	c.situation.see(situationOf(c.view.actor), now)
	return c.change()
}

func (c *Catalog) Link(l Link, now time.Time) Change {
	if l != LinkConnected {
		c.view = view{}
		c.situation = switcher{}
		sameGameGoesOn := l == LinkStale
		if !sameGameGoesOn {
			c.kept = kept{}
		}
	}
	c.view.status = l.status()
	return c.Tick(now)
}

func (c *Catalog) Tick(now time.Time) Change {
	c.situation.tick(now)
	return c.change()
}

func (c *Catalog) change() Change {
	c.view.situation = c.situation.on
	next := read(&c.view)
	ch := diff(c.sent, next)
	c.sent = next
	return ch
}

type switcher struct {
	on        *situation
	next      *situation
	nextSince time.Time
}

func (s *switcher) see(seen *situation, now time.Time) {
	switch {
	case seen == nil || seen == s.on:
		s.on, s.next = seen, nil
	case seen != s.next:
		s.next, s.nextSince = seen, now
	}
	s.tick(now)
}

func (s *switcher) tick(now time.Time) {
	if now.Before(s.nextSince) {
		s.nextSince = now
	}
	if s.next != nil && now.Sub(s.nextSince) >= situationHold {
		s.on, s.next = s.next, nil
	}
}

type kept struct {
	life          life
	objective     objective
	fuelShipClass string
	fuelKnown     bool
}

func (k *kept) update(f *pb.TelemetryStreamResponse, ship *pb.VehicleState) {
	k.life.update(f)
	k.objective.update(f)
	k.updateFuel(ship)
}

func (k *kept) updateFuel(ship *pb.VehicleState) {
	if class := ship.GetClassName(); ship == nil || class != k.fuelShipClass {
		k.fuelShipClass, k.fuelKnown = class, false
	}
	if hydrogen(ship) > 0 {
		k.fuelKnown = true
	}
}

type snapshot struct {
	signals []protocol.Signal
	values  []protocol.Value
}

func read(v *view) *snapshot {
	s := &snapshot{
		signals: make([]protocol.Signal, 0, len(situations)+len(signals)),
		values:  make([]protocol.Value, 0, len(values)),
	}
	for i := range situations {
		s.signals = append(s.signals, protocol.Signal{ID: situations[i].id, On: v.situation == &situations[i]})
	}
	for _, e := range signals {
		s.signals = append(s.signals, protocol.Signal{ID: e.id, On: e.on(v)})
	}
	for _, e := range values {
		text, color := e.show(v)
		s.values = append(s.values, protocol.Value{ID: e.id, Text: text, Color: color})
	}
	return s
}

func diff(before, after *snapshot) Change {
	var ch Change
	for i, s := range after.signals {
		if before == nil || s != before.signals[i] {
			ch.Signals = append(ch.Signals, s)
		}
	}
	for i, v := range after.values {
		if before == nil || v != before.values[i] {
			ch.Values = append(ch.Values, v)
			ch.Urgent = ch.Urgent || v.ID == statusID
		}
	}
	return ch
}
