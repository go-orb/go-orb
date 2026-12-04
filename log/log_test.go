package log_test

import (
	"context"
	"log/slog"
	"sync"
	"testing"

	"github.com/go-orb/go-orb/log"
)

// capture is a slog.Handler that keeps every record it is given.
type capture struct {
	mu      *sync.Mutex
	records *[]slog.Record
	attrs   []slog.Attr
}

func newCapture() *capture {
	return &capture{mu: &sync.Mutex{}, records: &[]slog.Record{}}
}

func (c *capture) Enabled(_ context.Context, _ slog.Level) bool { return true }

func (c *capture) Handle(_ context.Context, r slog.Record) error {
	rec := r.Clone()
	rec.AddAttrs(c.attrs...)

	c.mu.Lock()
	defer c.mu.Unlock()

	*c.records = append(*c.records, rec)

	return nil
}

func (c *capture) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &capture{mu: c.mu, records: c.records, attrs: append(append([]slog.Attr{}, c.attrs...), attrs...)}
}

func (c *capture) WithGroup(_ string) slog.Handler { return c }

func (c *capture) taken() []slog.Record {
	c.mu.Lock()
	defer c.mu.Unlock()

	out := append([]slog.Record{}, *c.records...)
	*c.records = (*c.records)[:0]

	return out
}

// provider hands out the capture handler.
type provider struct {
	handler *capture
}

func (p *provider) Key() string                    { return "capture" }
func (p *provider) Start() error                   { return nil }
func (p *provider) Stop(_ context.Context) error   { return nil }
func (p *provider) Handler() (slog.Handler, error) { return p.handler, nil }

func newLogger(t *testing.T, opts ...log.Option) (log.Logger, *capture) {
	t.Helper()

	h := newCapture()
	reg := log.NewRegistry(log.PluginRegistration{
		Name: "capture",
		Factory: func(_ []string, _ map[string]any, _ ...log.Option) (log.ProviderType, error) {
			return log.ProviderType{Provider: &provider{handler: h}}, nil
		},
	})

	opts = append([]log.Option{log.WithPlugin("capture")}, opts...)

	logger, err := reg.NewConfigDatas([]string{}, map[string]any{}, opts...)
	if err != nil {
		t.Fatalf("new logger: %v", err)
	}

	return logger, h
}

func attrsOf(t *testing.T, r slog.Record) map[string]any {
	t.Helper()

	out := map[string]any{}

	r.Attrs(func(a slog.Attr) bool {
		out[a.Key] = a.Value.Any()
		return true
	})

	return out
}

// WithLevel built its logger from the raw plugin handler, dropping the level
// wrapper entirely, so the new level was reported but never applied.
func TestWithLevelFilters(t *testing.T) {
	logger, handler := newLogger(t, log.WithLevel("DEBUG"))

	logger.Debug("visible")

	if got := len(handler.taken()); got != 1 {
		t.Fatalf("got %d records, want 1", got)
	}

	quiet := logger.WithLevel("ERROR")

	if got, want := quiet.Level(), slog.LevelError; got != want {
		t.Errorf("got: %v, want: %v", got, want)
	}

	quiet.Debug("should be dropped")
	quiet.Info("should be dropped")

	if got := len(handler.taken()); got != 0 {
		t.Fatalf("got %d records, want 0", got)
	}

	quiet.Error("should be kept")

	if got := len(handler.taken()); got != 1 {
		t.Fatalf("got %d records, want 1", got)
	}
}

// WithLevel also has to carry the fields of the logger it copies.
func TestWithLevelKeepsFields(t *testing.T) {
	logger, handler := newLogger(t, log.WithLevel("DEBUG"))
	logger = logger.With("service", "test")

	logger.WithLevel("DEBUG").Info("hello")

	records := handler.taken()
	if len(records) != 1 {
		t.Fatalf("got %d records, want 1", len(records))
	}

	if got, want := attrsOf(t, records[0])["service"], "test"; got != want {
		t.Errorf("got: %v, want: %v", got, want)
	}
}

// Two loggers derived from the same parent used to append into the parent's
// backing array and overwrite each other's fields.
func TestWithSiblingsDontClobber(t *testing.T) {
	base, handler := newLogger(t, log.WithLevel("DEBUG"), log.WithFields(map[string]any{"a": "1", "b": "2"}))

	first := base.With("first", "yes")
	second := base.With("second", "yes")

	// WithLevel re-applies the tracked fields, which is where the aliasing showed.
	first.WithLevel("DEBUG").Info("hello")
	second.WithLevel("DEBUG").Info("hello")

	records := handler.taken()
	if len(records) != 2 {
		t.Fatalf("got %d records, want 2", len(records))
	}

	if got := attrsOf(t, records[0]); got["first"] != "yes" || got["second"] != nil {
		t.Errorf("first logger got: %+v", got)
	}

	if got := attrsOf(t, records[1]); got["second"] != "yes" || got["first"] != nil {
		t.Errorf("second logger got: %+v", got)
	}
}

func TestLevels(t *testing.T) {
	logger, handler := newLogger(t, log.WithLevel("INFO"))

	logger.Trace("nope")
	logger.Debug("nope")

	if got := len(handler.taken()); got != 0 {
		t.Errorf("got %d records, want 0", got)
	}

	logger.Info("yes")
	logger.Warn("yes")
	logger.Error("yes")

	if got := len(handler.taken()); got != 3 {
		t.Errorf("got %d records, want 3", got)
	}
}
