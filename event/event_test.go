package event

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/go-orb/go-orb/codecs"
)

func TestConsumeOptionsDefaultAutoAck(t *testing.T) {
	opts := NewConsumeOptions()
	if !opts.AutoAck {
		t.Fatal("expected NewConsumeOptions().AutoAck to default to true")
	}

	manual := NewConsumeOptions(WithAutoAck(false, time.Second))
	if manual.AutoAck {
		t.Fatal("expected WithAutoAck(false, ...) to set AutoAck to false")
	}
}

func TestEventNilAckNackAndJSON(t *testing.T) {
	ev := &Event{ID: "1", Topic: "test"}

	err := ev.Ack()
	if err != nil {
		t.Fatalf("Ack with nil ackFunc returned error: %v", err)
	}

	err = ev.Nack()
	if err != nil {
		t.Fatalf("Nack with nil nackFunc returned error: %v", err)
	}

	b, err := json.Marshal(ev) //nolint:musttag
	if err != nil {
		t.Fatalf("json.Marshal(Event): %v", err)
	}

	var m map[string]any

	err = json.Unmarshal(b, &m)
	if err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}

	if _, ok := m["Handler"]; ok {
		t.Fatalf("Event.Handler must be omitted from JSON, got %s", string(b))
	}
}

func TestRequestAndPublishOptionsDefaults(t *testing.T) {
	ro := NewRequestOptions(WithRequestResponseMetadata(nil))
	if ro.Metadata == nil {
		t.Fatal("WithRequestResponseMetadata(nil) must not nil out Metadata")
	}

	po := NewPublishOptions(WithPublishTimestamp(time.Time{}))
	if po.Timestamp.IsZero() {
		t.Fatal("NewPublishOptions must fall back to current time on zero timestamp")
	}
}

type noopClient struct {
	Client

	codecs codecs.Resolver
}

func (c noopClient) Codecs() codecs.Resolver { return c.codecs }

func (noopClient) Request(_ context.Context, _ *Req[[]byte, any], _ ...RequestOption) ([]byte, error) {
	return nil, errors.New("should not be called when codec lookup fails")
}

func TestReqRequestReturnsEarlyOnCodecError(t *testing.T) {
	_, err := Request[string](
		context.Background(),
		noopClient{codecs: codecs.NewRegistry()},
		"topic",
		"payload",
		WithRequestContentType("application/x-does-not-exist"),
	)
	if err == nil {
		t.Fatal("expected error for unknown content type")
	}
}
