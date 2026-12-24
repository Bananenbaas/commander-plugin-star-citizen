package telemetrytest

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
)

const maxSessionLine = 1 << 20

type Moment struct {
	At    time.Duration
	Frame *pb.TelemetryStreamResponse
}

func (m Moment) GameIsOff() bool { return m.Frame == nil }

func ReadSession(from io.Reader) ([]Moment, error) {
	var session []Moment
	scanner := bufio.NewScanner(from)
	scanner.Buffer(nil, maxSessionLine)
	for scanner.Scan() {
		m, err := parseMoment(scanner.Bytes())
		if err == nil && len(session) > 0 && m.At <= session[len(session)-1].At {
			err = errors.New("the time is not after the line before")
		}
		if err != nil {
			return nil, fmt.Errorf("session line %d: %w", len(session)+1, err)
		}
		session = append(session, m)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("session line %d: %w", len(session)+1, err)
	}
	if len(session) == 0 {
		return nil, errors.New("the session is empty")
	}
	return session, nil
}

func parseMoment(line []byte) (Moment, error) {
	var raw struct {
		Ms    int64
		Frame json.RawMessage
	}
	if err := json.Unmarshal(line, &raw); err != nil {
		return Moment{}, err
	}
	m := Moment{At: time.Duration(raw.Ms) * time.Millisecond}
	if raw.Frame == nil {
		return m, nil
	}
	m.Frame = &pb.TelemetryStreamResponse{}
	return m, protojson.Unmarshal(raw.Frame, m.Frame)
}
