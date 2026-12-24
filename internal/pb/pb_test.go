package pb_test

import (
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
)

func TestGeneratedTypes(t *testing.T) {
	frame, err := proto.Marshal(&pb.TelemetryStreamResponse{
		Header: &pb.FrameHeader{Sequence: 7},
		Actor: &pb.ActorFrame{State: &pb.ActorState{
			Locomotion: pb.ActorLocomotionState_ACTOR_LOCOMOTION_STATE_SEATED,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var got pb.TelemetryStreamResponse
	if err := proto.Unmarshal(frame, &got); err != nil {
		t.Fatal(err)
	}
	if seq := got.GetHeader().GetSequence(); seq != 7 {
		t.Errorf("sequence = %d, want 7", seq)
	}
	if l := got.GetActor().GetState().GetLocomotion(); l != pb.ActorLocomotionState_ACTOR_LOCOMOTION_STATE_SEATED {
		t.Errorf("locomotion = %v, want seated", l)
	}
	const service = "sc.game.telemetry.v1.GameTelemetryService"
	if name := pb.GameTelemetryService_ServiceDesc.ServiceName; name != service {
		t.Errorf("service = %q, want %q", name, service)
	}
}
