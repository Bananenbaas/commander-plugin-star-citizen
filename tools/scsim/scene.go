package main

import (
	"fmt"
	"strings"
	"sync"

	"google.golang.org/protobuf/proto"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
)

const (
	gearUp      = pb.VehicleComponentDeploymentState_VEHICLE_COMPONENT_DEPLOYMENT_STATE_RETRACTED
	gearGoesOut = pb.VehicleComponentDeploymentState_VEHICLE_COMPONENT_DEPLOYMENT_STATE_DEPLOYING
	gearDown    = pb.VehicleComponentDeploymentState_VEHICLE_COMPONENT_DEPLOYMENT_STATE_DEPLOYED
)

type shipSwitch struct {
	action    string
	name      string
	whenOn    string
	whenOff   string
	isOn      func(*pb.VehicleState) bool
	setSwitch func(ship *pb.VehicleState, on bool)
}

var shipSwitches = []shipSwitch{
	{
		action: "v_toggle_landing_system", name: "gear", whenOn: "down", whenOff: "up",
		isOn: func(ship *pb.VehicleState) bool {
			gear := ship.GetFlight().GetState().GetGear()
			return gear == gearDown || gear == gearGoesOut
		},
		setSwitch: func(ship *pb.VehicleState, on bool) {
			if ship.Flight == nil {
				ship.Flight = &pb.VehicleFlight{}
			}
			if ship.Flight.State == nil {
				ship.Flight.State = &pb.VehicleFlightState{}
			}
			ship.Flight.State.Gear = gearUp.Enum()
			if on {
				ship.Flight.State.Gear = gearDown.Enum()
			}
		},
	},
	{
		action: "v_power_toggle_shields", name: "shields", whenOn: "on", whenOff: "off",
		isOn: func(ship *pb.VehicleState) bool { return ship.GetPower().GetShieldGenerators() },
		setSwitch: func(ship *pb.VehicleState, on bool) {
			if ship.Power == nil {
				ship.Power = &pb.VehiclePowerState{}
			}
			ship.Power.ShieldGenerators = on
		},
	},
	{
		action: "v_lights", name: "lights", whenOn: "on", whenOff: "off",
		isOn:      func(ship *pb.VehicleState) bool { return ship.GetLightsEnabled() },
		setSwitch: func(ship *pb.VehicleState, on bool) { ship.LightsEnabled = on },
	},
}

func (s *shipSwitch) describe(ship *pb.VehicleState) string {
	if s.isOn(ship) {
		return s.name + " " + s.whenOn
	}
	return s.name + " " + s.whenOff
}

type scene struct {
	mu      sync.Mutex
	session *pb.TelemetryStreamResponse
	pressed map[string]bool
}

func (s *scene) change(next *pb.TelemetryStreamResponse) {
	s.mu.Lock()
	defer s.mu.Unlock()
	before, after := s.session.GetVehicle().GetState(), next.GetVehicle().GetState()
	for _, w := range shipSwitches {
		if after == nil || w.isOn(before) != w.isOn(after) {
			delete(s.pressed, w.action)
		}
	}
	s.session = next
}

func (s *scene) press(action string) (effect string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, w := range shipSwitches {
		if w.action != action {
			continue
		}
		if s.session.GetVehicle().GetState() == nil {
			return "not in a ship"
		}
		if s.pressed == nil {
			s.pressed = make(map[string]bool)
		}
		s.pressed[action] = !s.pressed[action]
		return w.describe(s.shown().GetVehicle().GetState())
	}
	return ""
}

func (s *scene) frame(sequence uint64) *pb.TelemetryStreamResponse {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.shown()
	f.Header = &pb.FrameHeader{Sequence: sequence, GameTimeUnixMs: f.GetHeader().GetGameTimeUnixMs()}
	return f
}

func (s *scene) shown() *pb.TelemetryStreamResponse {
	f := proto.CloneOf(s.session)
	for _, w := range shipSwitches {
		if s.pressed[w.action] {
			ship := f.GetVehicle().GetState()
			w.setSwitch(ship, !w.isOn(ship))
		}
	}
	return f
}

func lowerName(state fmt.Stringer, prefix string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimPrefix(state.String(), prefix), "_", " "))
}
