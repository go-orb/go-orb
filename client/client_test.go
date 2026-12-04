package client

import (
	"context"
	"errors"
	"testing"

	"github.com/go-orb/go-orb/registry"
)

const testService = "com.example.svc"

// RequestInfo used to dereference a nil pointer when the context had no infos,
// so the `ok` return was never reached by callers.
func TestRequestInfoWithoutValue(t *testing.T) {
	infos, ok := RequestInfo(context.Background())
	if ok {
		t.Error("an empty context should not carry request infos")
	}

	if infos != (RequestInfos{}) {
		t.Errorf("got: %+v, want the zero value", infos)
	}
}

func TestRequestInfo(t *testing.T) {
	want := RequestInfos{Service: testService, Endpoint: "Say.Hello", Transport: "http", Address: "127.0.0.1:8080"}
	ctx := context.WithValue(context.Background(), RequestInfosKey{}, &want)

	got, ok := RequestInfo(ctx)
	if !ok {
		t.Fatal("request infos should have been found")
	}

	if got != want {
		t.Errorf("got: %+v, want: %+v", got, want)
	}
}

func TestSelectRandomNodeWithoutNodes(t *testing.T) {
	_, err := SelectRandomNode(context.Background(), testService, nil)
	if !errors.Is(err, ErrNoNodes) {
		t.Errorf("got: %v, want: %v", err, ErrNoNodes)
	}
}

func TestSelectRandomNode(t *testing.T) {
	nodes := []registry.ServiceNode{
		{Name: testService, Node: "a"},
		{Name: testService, Node: "b"},
	}

	for range 32 {
		got, err := SelectRandomNode(context.Background(), testService, nodes)
		if err != nil {
			t.Fatalf("select: %v", err)
		}

		if got.Node != "a" && got.Node != "b" {
			t.Fatalf("got an unknown node: %+v", got)
		}
	}
}
