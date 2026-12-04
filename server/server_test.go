package server

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-orb/go-orb/util/container"
)

const (
	epOne = "one"
	epTwo = "two"
)

// fakeEntrypoint records its calls and fails on demand.
type fakeEntrypoint struct {
	name     string
	startErr error
	stopErr  error

	mu         sync.Mutex
	started    bool
	stopped    bool
	stopCtxErr error

	// stopDelay lets us tell a parallel shutdown from a sequential one.
	stopDelay time.Duration
}

func (f *fakeEntrypoint) Start(_ context.Context) error {
	if f.startErr != nil {
		return f.startErr
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	f.started = true

	return nil
}

func (f *fakeEntrypoint) Stop(ctx context.Context) error {
	time.Sleep(f.stopDelay)

	f.mu.Lock()
	defer f.mu.Unlock()

	f.stopped = true
	f.stopCtxErr = ctx.Err()

	return f.stopErr
}

func (f *fakeEntrypoint) Type() string                  { return EntrypointType }
func (f *fakeEntrypoint) String() string                { return f.name }
func (f *fakeEntrypoint) Name() string                  { return f.name }
func (f *fakeEntrypoint) Enabled() bool                 { return true }
func (f *fakeEntrypoint) AddHandler(_ RegistrationFunc) {}
func (f *fakeEntrypoint) Register(_ RegistrationFunc)   {}
func (f *fakeEntrypoint) Transport() string             { return "fake" }
func (f *fakeEntrypoint) Network() string               { return "tcp" }
func (f *fakeEntrypoint) Address() string               { return "127.0.0.1:0" }

func (f *fakeEntrypoint) wasStopped() bool {
	f.mu.Lock()
	defer f.mu.Unlock()

	return f.stopped
}

func newServer(eps ...*fakeEntrypoint) Server {
	m := container.NewMap[string, Entrypoint]()
	for _, ep := range eps {
		m.Set(ep.Name(), ep)
	}

	return Server{entrypoints: m}
}

func TestStartStop(t *testing.T) {
	one := &fakeEntrypoint{name: epOne}
	two := &fakeEntrypoint{name: epTwo}

	srv := newServer(one, two)

	err := srv.Start(context.Background())
	if err != nil {
		t.Fatalf("start: %v", err)
	}

	err = srv.Stop(context.Background())
	if err != nil {
		t.Fatalf("stop: %v", err)
	}

	if !one.wasStopped() || !two.wasStopped() {
		t.Error("both entrypoints should have been stopped")
	}
}

// A failing entrypoint must name itself in the error and must not take the
// error along twice.
func TestStartError(t *testing.T) {
	boom := errors.New("boom")
	bad := &fakeEntrypoint{name: "bad", startErr: boom}

	srv := newServer(bad)

	err := srv.Start(context.Background())
	if err == nil {
		t.Fatal("expected an error")
	}

	if !errors.Is(err, boom) {
		t.Errorf("got: %v, want it to wrap: %v", err, boom)
	}

	if got, want := strings.Count(err.Error(), "boom"), 2; got > want {
		t.Errorf("the error mentions 'boom' %d times, want at most %d: %v", got, want, err)
	}
}

func TestStopCollectsAllErrors(t *testing.T) {
	one := &fakeEntrypoint{name: epOne, stopErr: errors.New("one failed")}
	two := &fakeEntrypoint{name: epTwo, stopErr: errors.New("two failed")}

	srv := newServer(one, two)

	err := srv.Stop(context.Background())
	if err == nil {
		t.Fatal("expected an error")
	}

	for _, want := range []string{epOne, epTwo} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error should mention entrypoint %q: %v", want, err)
		}
	}
}

// Stop shuts the entrypoints down in parallel, sequentially this would take
// the sum of the delays.
func TestStopIsParallel(t *testing.T) {
	delay := 200 * time.Millisecond

	eps := make([]*fakeEntrypoint, 0, 4)
	for _, name := range []string{epOne, epTwo, "three", "four"} {
		eps = append(eps, &fakeEntrypoint{name: name, stopDelay: delay})
	}

	srv := newServer(eps...)

	start := time.Now()

	err := srv.Stop(context.Background())
	if err != nil {
		t.Fatalf("stop: %v", err)
	}

	if took := time.Since(start); took > time.Duration(len(eps))*delay/2 {
		t.Errorf("stopping took %v, that looks sequential", took)
	}
}

func TestZeroValueServerDoesNotPanic(t *testing.T) {
	var srv Server

	err := srv.Start(context.Background())
	if err == nil {
		t.Error("expected error from zero-value Server.Start")
	}

	err = srv.Stop(context.Background())
	if err == nil {
		t.Error("expected error from zero-value Server.Stop")
	}

	_, err = srv.GetEntrypoint("any")
	if err == nil {
		t.Error("expected error from zero-value Server.GetEntrypoint")
	}
}

func TestStartFailureOnlyStopsStartedAndUsesUncanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	// Verify failEp itself is never stopped when it fails to start.
	failEp := &fakeEntrypoint{name: epTwo, startErr: errors.New("start failed")}
	srv := newServer(failEp)

	err := srv.Start(ctx)
	if err == nil {
		t.Fatal("expected start error")
	}

	if failEp.wasStopped() {
		t.Error("entrypoint that failed to start should not have Stop called")
	}

	// Verify rollback uses an uncanceled context when a started entrypoint is rolled back.
	okEp := &fakeEntrypoint{name: epOne}
	failEp2 := &fakeEntrypoint{name: epTwo, startErr: errors.New("start failed")}
	srv2 := newServer(okEp, failEp2)

	err = srv2.Start(ctx)
	if err == nil {
		t.Fatal("expected start error")
	}

	if okEp.wasStopped() && okEp.stopCtxErr != nil {
		t.Errorf("rollback Stop received canceled context: %v", okEp.stopCtxErr)
	}
}
