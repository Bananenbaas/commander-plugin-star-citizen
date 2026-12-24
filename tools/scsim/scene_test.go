package main

import (
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/frametest"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
)

const gearAction = "v_toggle_landing_system"

func wantGear(t *testing.T, s *scene, want pb.VehicleComponentDeploymentState) {
	t.Helper()
	if got := s.frame(1).GetVehicle().GetState().GetFlight().GetState().GetGear(); got != want {
		t.Errorf("gear %v, want %v", got, want)
	}
}

func pilotWithGear(state pb.VehicleComponentDeploymentState) *pb.TelemetryStreamResponse {
	f := frametest.Pilot()
	f.Vehicle.State.Flight.State.Gear = state.Enum()
	return f
}

func TestPressedSwitchStaysUntilTheSessionChangesIt(t *testing.T) {
	var s scene
	s.change(pilotWithGear(gearDown))
	if effect := s.press(gearAction); effect != "gear up" {
		t.Errorf("effect %q", effect)
	}
	wantGear(t, &s, gearUp)

	s.change(pilotWithGear(gearDown))
	wantGear(t, &s, gearUp)

	s.change(pilotWithGear(gearUp))
	wantGear(t, &s, gearUp)
	s.change(pilotWithGear(gearDown))
	wantGear(t, &s, gearDown)
}

func TestSecondPressPutsItBack(t *testing.T) {
	var s scene
	s.change(pilotWithGear(gearDown))
	s.press(gearAction)
	if effect := s.press(gearAction); effect != "gear down" {
		t.Errorf("effect %q", effect)
	}
	wantGear(t, &s, gearDown)
}

func TestLeavingTheShipForgetsThePresses(t *testing.T) {
	var s scene
	s.change(pilotWithGear(gearUp))
	s.press(gearAction)
	s.change(frametest.OnFoot())
	if effect := s.press(gearAction); effect != "not in a ship" {
		t.Errorf("effect %q", effect)
	}
	s.change(pilotWithGear(gearUp))
	wantGear(t, &s, gearUp)
}

func TestEverySwitchTurnsInAnEmptyShipToo(t *testing.T) {
	for _, w := range shipSwitches {
		t.Run(w.action, func(t *testing.T) {
			var s scene
			empty := frametest.Pilot()
			empty.Vehicle.State = &pb.VehicleState{Name: "Test Ship"}
			before := proto.CloneOf(empty)
			s.change(empty)
			for _, want := range []bool{true, false} {
				s.press(w.action)
				if got := w.isOn(s.frame(1).GetVehicle().GetState()); got != want {
					t.Errorf("on is %v, want %v", got, want)
				}
			}
			if !proto.Equal(empty, before) {
				t.Error("the session's own frame was changed")
			}
		})
	}
}

func TestTheTimeOfTheSessionIsKept(t *testing.T) {
	var s scene
	f := frametest.Full()
	s.change(f)
	if got := s.frame(7).GetHeader(); got.GetGameTimeUnixMs() != f.Header.GameTimeUnixMs || got.GetSequence() != 7 {
		t.Errorf("header %v", got)
	}
}
