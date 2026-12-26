package catalog

import (
	"time"

	"github.com/Bananenbaas/commander-plugins/protocol"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/texts"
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

func (l Link) status() texts.Word {
	switch l {
	case LinkConnected:
		return texts.Connected
	case LinkNoPassphrase:
		return texts.NoPassphrase
	case LinkWrongPassphrase:
		return texts.WrongPassphrase
	case LinkStale:
		return texts.NoData
	}
	return texts.Offline
}

type Change struct {
	Values     []protocol.Value
	SlowValues []protocol.Value
	Signals    []protocol.Signal
	Urgent     bool
}

func (c Change) Empty() bool { return len(c.Values)+len(c.SlowValues)+len(c.Signals) == 0 }

type Catalog struct {
	texts     *texts.Texts
	view      view
	kept      kept
	situation switcher
	sent      *snapshot
}

func New(t *texts.Texts) *Catalog {
	return &Catalog{texts: t, view: view{status: LinkOffline.status()}}
}

func (c *Catalog) Hello(features []string) protocol.Hello {
	var h protocol.Hello
	for _, s := range situations {
		h.Signals = append(h.Signals, protocol.Entry{ID: s.id, Name: c.texts.Signals[s.id]})
	}
	for _, s := range signals {
		h.Signals = append(h.Signals, protocol.Entry{ID: s.id, Name: c.texts.Signals[s.id]})
	}
	for _, v := range values {
		text := c.texts.Values[v.id]
		h.Values = append(h.Values, protocol.Entry{
			ID: v.id, Name: text.Name, Group: c.texts.Groups[v.group], Examples: text.Examples,
		})
	}
	for _, a := range Actions {
		if a.IsFor(features) {
			text := c.texts.Actions[a.ID]
			h.Actions = append(h.Actions, protocol.Entry{
				ID: a.ID, Name: text.Name, Group: c.texts.Groups[a.Group],
				Set: c.texts.Sets[a.Set], Choice: text.Choice, Relative: a.IsStep,
				Confirm: a.NeedsConfirm, Warning: text.Warning,
			})
		}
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
	c.view.texts = c.texts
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
	contract      contract
	lastEvent     texts.Word
	fuelShipClass string
	fuelKnown     bool
}

func (k *kept) update(f *pb.TelemetryStreamResponse, ship *pb.VehicleState) {
	k.life.update(f)
	k.contract.update(f)
	k.updateLastEvent(f.GetEvents())
	k.updateFuel(ship)
}

func (k *kept) updateLastEvent(events *pb.EventsFrame) {
	for _, e := range events.GetEvents() {
		if word, known := eventWords[e.GetType()]; known {
			k.lastEvent = word
		}
	}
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
		now := e.show(v)
		s.values = append(s.values, protocol.Value{ID: e.id, Text: now.text, Color: now.color, Symbol: symbolOf(e.id, now.state)})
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
		switch {
		case before != nil && v == before.values[i]:
		case values[i].isSlow:
			ch.SlowValues = append(ch.SlowValues, v)
		default:
			ch.Values = append(ch.Values, v)
			ch.Urgent = ch.Urgent || v.ID == statusID
		}
	}
	return ch
}
