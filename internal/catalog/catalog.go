// Package catalog turns the game's telemetry frames into the values and
// signals that Commander shows, and says which of them changed.
//
// The game is another program: every part of a frame can be missing, numbers
// can be anything, and a newer game can send states that are not known here.
// What cannot be right makes a signal off and a value empty.
package catalog

import (
	"time"

	"github.com/Bananenbaas/commander-plugins/protocol"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
)

// situationHold is how long a situation must be seen without a break before
// its signal goes on, so that cycling through modes does not flicker.
const situationHold = 500 * time.Millisecond

// Link is the state of the connection to the game.
type Link int

const (
	LinkOffline Link = iota
	LinkConnected
	LinkNoPassphrase
	LinkWrongPassphrase
	LinkStale // connected, but the game sends nothing new
)

// status gives the text of the value "status".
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

// Change is what differs from everything returned before.
type Change struct {
	Values  []protocol.Value
	Signals []protocol.Signal
	// Urgent asks to write the values at once too: the status changed, as it
	// does with every change of the link.
	Urgent bool
}

func (c Change) Empty() bool { return len(c.Values) == 0 && len(c.Signals) == 0 }

// Catalog remembers what Commander was told, and what later frames do not
// repeat. It is not safe for concurrent use: one goroutine owns it.
type Catalog struct {
	view      view
	kept      kept
	situation switcher
	sent      *snapshot // nil until the first Change
}

func New() *Catalog { return &Catalog{view: view{status: LinkOffline.status()}} }

// Hello lists everything the plugin offers.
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

// Frame takes in one frame. The Catalog looks at f again in later calls, so f
// must not be changed afterwards.
func (c *Catalog) Frame(f *pb.TelemetryStreamResponse, now time.Time) Change {
	c.view = look(f)
	c.kept.update(f, c.view.ship)
	c.view.kept = c.kept
	c.situation.see(situationOf(c.view.actor), now)
	return c.change()
}

// Link takes in a change of the connection. Without one nothing is known, so
// everything but the status is off or empty.
func (c *Catalog) Link(l Link, now time.Time) Change {
	if l != LinkConnected {
		c.view = view{}
		c.situation = switcher{}
		if l != LinkStale { // the same game goes on after a still picture
			c.kept = kept{}
		}
	}
	c.view.status = l.status()
	return c.Tick(now)
}

// Tick ends the hold of a situation when no frame comes to do so.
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

// switcher holds back a new situation until it was seen long enough.
type switcher struct {
	on    *situation // nil is none
	next  *situation // seen since the time below, not on yet
	since time.Time
}

func (s *switcher) see(seen *situation, now time.Time) {
	switch {
	case seen == nil || seen == s.on:
		s.on, s.next = seen, nil
	case seen != s.next:
		s.next, s.since = seen, now
	}
	s.tick(now)
}

func (s *switcher) tick(now time.Time) {
	if s.next != nil && now.Sub(s.since) >= situationHold {
		s.on, s.next = s.next, nil
	}
}

// kept is what the game tells once, while the plugin needs it for longer.
type kept struct {
	life      life
	objective string
	fuelShip  string // the class name of the last ship
	fuelKnown bool   // that ship has sent fuel
}

func (k *kept) update(f *pb.TelemetryStreamResponse, ship *pb.VehicleState) {
	k.life.update(f)

	if f.GetGame().GetState() == pb.GameState_GAME_STATE_FRONT_END {
		k.objective = ""
	} else if actor := f.GetActor().GetState(); actor != nil {
		// Without the player's state nothing is known about the contract. The
		// game does not send its details again, so they are kept then.
		contract := actor.GetTrackedContract()
		if contract.GetRevision() == 0 {
			k.objective = ""
		} else if details := contract.GetDetails(); details != nil {
			k.objective = clean(details.GetCurrentObjective().GetText())
		}
	}

	if ship != nil {
		if class := ship.GetClassName(); class != k.fuelShip {
			k.fuelShip, k.fuelKnown = class, false
		}
		if hydrogen(ship) > 0 {
			k.fuelKnown = true
		}
	}
}

// snapshot is the state of every entry, in the order of the lists.
type snapshot struct {
	signals []protocol.Signal
	values  []protocol.Value
}

// read applies the rules of all entries.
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

// diff gives what is new in after. Without a before that is everything.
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
