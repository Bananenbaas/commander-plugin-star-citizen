package telemetrytest

import (
	"context"
	"errors"
	"net"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
)

const (
	List    = "ListTriggerableActions"
	Stream  = "TelemetryStream"
	Trigger = "TriggerGameAction"
)

const bufferSize = 1 << 20

var errNotRunning = errors.New("the fake game does not run")

type Call struct {
	At         time.Time
	Method     string
	Passphrase string
}

type Answered struct {
	Method   string
	Action   string
	Accepted bool
}

type Fake struct {
	mu            sync.Mutex
	server        *grpc.Server
	listener      *bufconn.Listener
	accepted      []string
	actions       []string
	listError     error
	listHangs     bool
	listDelay     time.Duration
	triggerStatus pb.TriggerGameActionStatus
	triggerError  error
	triggerHangs  bool
	onTrigger     func()
	onAnswer      func(Answered)
	streams       []*stream
	calls         []Call
	triggers      []*pb.TriggerGameActionRequest
}

type stream struct {
	next chan step
	done <-chan struct{}
}

type step struct {
	frame *pb.TelemetryStreamResponse
	ends  bool
	err   error
}

func New() *Fake {
	f := &Fake{triggerStatus: pb.TriggerGameActionStatus_TRIGGER_GAME_ACTION_STATUS_OK}
	f.Start()
	return f
}

func Listen(t testing.TB, f *Fake) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(f.Close)
	go f.Serve(l)
	return l.Addr().String()
}

func (f *Fake) Start() {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.server != nil {
		return
	}
	f.server = grpc.NewServer(grpc.WaitForHandlers(true))
	pb.RegisterGameTelemetryServiceServer(f.server, service{fake: f})
	f.listener = bufconn.Listen(bufferSize)
	go f.server.Serve(f.listener)
}

func (f *Fake) Stop() {
	if server := f.takeServer(); server != nil {
		server.Stop()
	}
}

func (f *Fake) Drain() {
	if server := f.takeServer(); server != nil {
		server.GracefulStop()
	}
}

func (f *Fake) takeServer() *grpc.Server {
	f.mu.Lock()
	defer f.mu.Unlock()
	server := f.server
	f.server, f.listener = nil, nil
	return server
}

func (f *Fake) Close() { f.Stop() }

func (f *Fake) Serve(l net.Listener) error {
	f.mu.Lock()
	server := f.server
	f.mu.Unlock()
	if server == nil {
		l.Close()
		return errNotRunning
	}
	return server.Serve(l)
}

func (f *Fake) Dial(ctx context.Context) (net.Conn, error) {
	f.mu.Lock()
	l := f.listener
	f.mu.Unlock()
	if l == nil {
		return nil, errNotRunning
	}
	return l.DialContext(ctx)
}

func (f *Fake) Accept(passphrases ...string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.accepted = slices.Clone(passphrases)
}

func (f *Fake) Actions(names ...string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.actions = slices.Clone(names)
}

func (f *Fake) AnswerList(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.listError, f.listHangs = err, false
}

func (f *Fake) HangList() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.listHangs = true
}

func (f *Fake) DelayList(by time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.listDelay = by
}

func (f *Fake) AnswerTrigger(s pb.TriggerGameActionStatus, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.triggerStatus, f.triggerError, f.triggerHangs = s, err, false
}

func (f *Fake) HangTrigger() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.triggerHangs = true
}

func (f *Fake) OnTrigger(do func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.onTrigger = do
}

func (f *Fake) OnAnswer(do func(Answered)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.onAnswer = do
}

func (f *Fake) answered(method, action string, refused error) {
	f.mu.Lock()
	onAnswer := f.onAnswer
	f.mu.Unlock()
	if onAnswer != nil {
		onAnswer(Answered{Method: method, Action: action, Accepted: refused == nil})
	}
}

func (f *Fake) Send(frame *pb.TelemetryStreamResponse) { f.toOpenStreams(step{frame: frame}) }

func (f *Fake) EndStream(err error) { f.toOpenStreams(step{ends: true, err: err}) }

func (f *Fake) toOpenStreams(s step) {
	f.mu.Lock()
	open := slices.Clone(f.streams)
	f.mu.Unlock()
	for _, to := range open {
		select {
		case to.next <- s:
		case <-to.done:
		}
	}
}

func (f *Fake) Calls() []Call {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.calls)
}

func (f *Fake) TriggerRequests() []*pb.TriggerGameActionRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.triggers)
}

func (f *Fake) Triggered() []string {
	var names []string
	for _, r := range f.TriggerRequests() {
		names = append(names, r.GetActionName())
	}
	return names
}

type service struct {
	pb.UnimplementedGameTelemetryServiceServer
	fake *Fake
}

func (s service) ListTriggerableActions(ctx context.Context, _ *pb.ListTriggerableActionsRequest) (*pb.ListTriggerableActionsResponse, error) {
	f := s.fake
	f.mu.Lock()
	refused := f.recordCall(ctx, List)
	hangs, delay, err := f.listHangs, f.listDelay, f.listError
	names := f.actions
	f.mu.Unlock()
	f.answered(List, "", refused)
	time.Sleep(delay)
	switch {
	case hangs:
		return nil, hang(ctx)
	case err != nil:
		return nil, err
	case refused != nil:
		return nil, refused
	}
	answer := &pb.ListTriggerableActionsResponse{}
	for _, name := range names {
		answer.Actions = append(answer.Actions, &pb.TriggerableAction{ActionName: name})
	}
	return answer, nil
}

func (s service) TriggerGameAction(ctx context.Context, r *pb.TriggerGameActionRequest) (*pb.TriggerGameActionResponse, error) {
	f := s.fake
	f.mu.Lock()
	refused := f.recordCall(ctx, Trigger)
	if refused == nil {
		f.triggers = append(f.triggers, r)
	}
	hangs, answer, err := f.triggerHangs, f.triggerStatus, f.triggerError
	onTrigger := f.onTrigger
	f.mu.Unlock()
	f.answered(Trigger, r.GetActionName(), refused)
	if onTrigger != nil {
		onTrigger()
	}
	switch {
	case refused != nil:
		return nil, refused
	case hangs:
		return nil, hang(ctx)
	case err != nil:
		return nil, err
	}
	return &pb.TriggerGameActionResponse{Status: answer}, nil
}

func (s service) TelemetryStream(_ *pb.TelemetryStreamRequest, out pb.GameTelemetryService_TelemetryStreamServer) error {
	f := s.fake
	open := &stream{next: make(chan step), done: out.Context().Done()}
	f.mu.Lock()
	refused := f.recordCall(out.Context(), Stream)
	if refused == nil {
		f.streams = append(f.streams, open)
	}
	f.mu.Unlock()
	f.answered(Stream, "", refused)
	if refused != nil {
		return refused
	}
	defer f.forget(open)
	for {
		select {
		case <-open.done:
			return hang(out.Context())
		case s := <-open.next:
			if s.ends {
				return s.err
			}
			if err := out.Send(s.frame); err != nil {
				return err
			}
		}
	}
}

func (f *Fake) recordCall(ctx context.Context, method string) (refused error) {
	passphrase, isBearer := strings.CutPrefix(authorization(ctx), "Bearer ")
	if !isBearer {
		passphrase = ""
	}
	f.calls = append(f.calls, Call{time.Now(), method, passphrase})
	if !isBearer || !slices.Contains(f.accepted, passphrase) {
		return status.Error(codes.Unauthenticated, "wrong passphrase")
	}
	return nil
}

func authorization(ctx context.Context) string {
	md, _ := metadata.FromIncomingContext(ctx)
	if values := md.Get("authorization"); len(values) == 1 {
		return values[0]
	}
	return ""
}

func (f *Fake) forget(s *stream) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.streams = slices.DeleteFunc(f.streams, func(open *stream) bool { return open == s })
}

func hang(ctx context.Context) error {
	<-ctx.Done()
	return status.FromContextError(ctx.Err()).Err()
}
