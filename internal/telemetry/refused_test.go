package telemetry

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"net"
	"sync"
	"testing"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/hpack"
	"google.golang.org/protobuf/proto"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
)

type refusingGame struct {
	refusals int

	mu            sync.Mutex
	triggers      int
	maxHeaderList uint32
}

func (g *refusingGame) dial(context.Context) (net.Conn, error) {
	ours, theirs := net.Pipe()
	go g.serve(theirs)
	return ours, nil
}

func (g *refusingGame) serve(conn net.Conn) {
	defer conn.Close()
	if _, err := io.ReadFull(conn, make([]byte, len(http2.ClientPreface))); err != nil {
		return
	}
	out := make(chan func(*http2.Framer) error, 100)
	defer close(out)
	go func() {
		framer := http2.NewFramer(conn, nil)
		for write := range out {
			write(framer)
		}
	}()
	out <- func(f *http2.Framer) error { return f.WriteSettings() }

	framer := http2.NewFramer(nil, conn)
	framer.ReadMetaHeaders = hpack.NewDecoder(4096, nil)
	for {
		frame, err := framer.ReadFrame()
		if err != nil {
			return
		}
		switch frame := frame.(type) {
		case *http2.SettingsFrame:
			if !frame.IsAck() {
				g.see(frame)
				out <- func(f *http2.Framer) error { return f.WriteSettingsAck() }
			}
		case *http2.MetaHeadersFrame:
			if answer := g.answer(frame.PseudoValue("path"), frame.StreamID); answer != nil {
				out <- answer
			}
		}
	}
}

func (g *refusingGame) see(settings *http2.SettingsFrame) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.maxHeaderList, _ = settings.Value(http2.SettingMaxHeaderListSize)
}

func (g *refusingGame) answer(path string, stream uint32) func(*http2.Framer) error {
	switch path {
	case pb.GameTelemetryService_ListTriggerableActions_FullMethodName:
		return reply(stream, &pb.ListTriggerableActionsResponse{
			Actions: []*pb.TriggerableAction{{ActionName: "v_lights"}},
		})
	case pb.GameTelemetryService_TriggerGameAction_FullMethodName:
		g.mu.Lock()
		defer g.mu.Unlock()
		g.triggers++
		if g.triggers <= g.refusals {
			return func(f *http2.Framer) error { return f.WriteRSTStream(stream, http2.ErrCodeRefusedStream) }
		}
		return reply(stream, &pb.TriggerGameActionResponse{Status: triggerOK})
	}
	return nil
}

func reply(stream uint32, message proto.Message) func(*http2.Framer) error {
	return func(f *http2.Framer) error {
		body, err := proto.Marshal(message)
		if err != nil {
			return err
		}
		const notCompressed = 0
		data := binary.BigEndian.AppendUint32([]byte{notCompressed}, uint32(len(body)))
		if err := f.WriteHeaders(http2.HeadersFrameParam{
			StreamID: stream, EndHeaders: true,
			BlockFragment: headerBlock(":status", "200", "content-type", "application/grpc"),
		}); err != nil {
			return err
		}
		if err := f.WriteData(stream, false, append(data, body...)); err != nil {
			return err
		}
		return f.WriteHeaders(http2.HeadersFrameParam{
			StreamID: stream, EndHeaders: true, EndStream: true,
			BlockFragment: headerBlock("grpc-status", "0"),
		})
	}
}

func headerBlock(namesAndValues ...string) []byte {
	var block bytes.Buffer
	encoder := hpack.NewEncoder(&block)
	for i := 0; i < len(namesAndValues); i += 2 {
		encoder.WriteField(hpack.HeaderField{Name: namesAndValues[i], Value: namesAndValues[i+1]})
	}
	return block.Bytes()
}

func (g *refusingGame) seen() (triggers int, maxHeaderList uint32) {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.triggers, g.maxHeaderList
}

func TestTriggerIsSentOnceWhenTheGameRefusesTheStream(t *testing.T) {
	for name, tt := range map[string]struct {
		refusals int
		want     error
	}{
		"never":  {0, nil},
		"once":   {1, ErrNotConnected},
		"always": {100, ErrNotConnected},
	} {
		t.Run(name, func(t *testing.T) {
			inBubble(t, func(t *testing.T, r *rig) {
				game := &refusingGame{refusals: tt.refusals}
				r.options.Dial = r.dial(game.dial)
				r.run()
				r.at(0)
				if _, err := r.client.Trigger(t.Context(), "v_lights"); err != tt.want {
					t.Errorf("got %v, want %v", err, tt.want)
				}
				if triggers, _ := game.seen(); triggers != 1 {
					t.Errorf("sent %d times, want 1", triggers)
				}
				if _, err := r.client.Trigger(t.Context(), "v_lights"); tt.refusals < 2 && err != nil {
					t.Errorf("the next press: %v", err)
				}
				if triggers, _ := game.seen(); triggers != 2 {
					t.Errorf("two presses were sent %d times", triggers)
				}
				r.wants("link", "0s Connected")
			})
		})
	}
}

func TestHeadersFromTheGameAreLimited(t *testing.T) {
	inBubble(t, func(t *testing.T, r *rig) {
		game := &refusingGame{}
		r.options.Dial = r.dial(game.dial)
		r.run()
		r.at(0)
		if _, limit := game.seen(); limit != 16<<10 {
			t.Errorf("the game may send %d bytes of headers, want %d", limit, 16<<10)
		}
	})
}
