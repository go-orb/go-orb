package orb

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"testing"

	"github.com/go-orb/go-orb/log"
	"github.com/go-orb/go-orb/types"
)

type fakeComponent struct {
	name      string
	startErr  error
	stopErr   error
	events    *[]string
	stopCtxOk bool
}

func (f *fakeComponent) Start(_ context.Context) error {
	*f.events = append(*f.events, "start:"+f.name)
	return f.startErr
}

func (f *fakeComponent) Stop(ctx context.Context) error {
	f.stopCtxOk = ctx.Err() == nil
	*f.events = append(*f.events, "stop:"+f.name)

	return f.stopErr
}

func (f *fakeComponent) Type() string   { return "fake" }
func (f *fakeComponent) String() string { return f.name }

func discardLogger() log.Logger {
	return log.Logger{Logger: slog.New(slog.DiscardHandler)}
}

func TestRunOrderAndReverseStop(t *testing.T) {
	var events []string

	comps := types.NewComponents()

	err := comps.Add(&fakeComponent{name: "first", events: &events}, 100)
	if err != nil {
		t.Fatalf("add first: %v", err)
	}

	err = comps.Add(&fakeComponent{name: "second", events: &events}, 200)
	if err != nil {
		t.Fatalf("add second: %v", err)
	}

	err = Run(context.Background(), comps, discardLogger(), func(_ context.Context) error {
		events = append(events, "work")
		return nil
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}

	want := []string{"start:first", "start:second", "work", "stop:second", "stop:first"}
	if !slices.Equal(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
}

func TestStartRollsBackOnFailureWithUncanceledContext(t *testing.T) {
	var events []string

	boom := errors.New("boom")
	first := &fakeComponent{name: "first", events: &events}
	second := &fakeComponent{name: "second", startErr: boom, events: &events}
	third := &fakeComponent{name: "third", events: &events}

	comps := types.NewComponents()

	err := comps.Add(first, 100)
	if err != nil {
		t.Fatalf("add first: %v", err)
	}

	err = comps.Add(second, 200)
	if err != nil {
		t.Fatalf("add second: %v", err)
	}

	err = comps.Add(third, 300)
	if err != nil {
		t.Fatalf("add third: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err = Start(ctx, comps, discardLogger())
	if !errors.Is(err, boom) {
		t.Fatalf("Start err = %v, want %v", err, boom)
	}

	want := []string{"start:first", "start:second", "stop:first"}
	if !slices.Equal(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}

	if !first.stopCtxOk {
		t.Error("rollback Stop should receive an uncanceled context")
	}
}
