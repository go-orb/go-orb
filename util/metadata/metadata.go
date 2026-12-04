// Package metadata is a way of defining message headers
//
// The maps handed out here are plain maps, not synchronized ones. They are
// meant to be filled by the transport that starts the request and to be read
// afterwards; a handler that hands the context to several goroutines must not
// let more than one of them write to the metadata.
package metadata

import (
	"context"
)

// Service is the key for the RPC Service.
const Service = "service"

// Method is the key for the RPC Method.
const Method = "method"

type incomingKey struct{}
type outgoingKey struct{}

// Incoming retrieves incoming metadata from the context.
//
// The returned map is the one stored in the context, writing to it is only safe
// while no other goroutine touches it.
func Incoming(ctx context.Context) (map[string]string, bool) {
	md, ok := ctx.Value(incomingKey{}).(map[string]string)
	return md, ok
}

// WithIncoming sets metadata as value to the context and returns context as well as the metadata.
//
// If the context already carries incoming metadata that map is returned as is,
// the caller is expected to be the only writer.
func WithIncoming(ctx context.Context) (context.Context, map[string]string) {
	if md, ok := ctx.Value(incomingKey{}).(map[string]string); ok {
		return ctx, md
	}

	md := make(map[string]string)
	ctx = context.WithValue(ctx, incomingKey{}, md)

	return ctx, md
}

// Outgoing retrieves outgoing metadata from the context.
//
// The returned map is the one stored in the context, writing to it is only safe
// while no other goroutine touches it.
func Outgoing(ctx context.Context) (map[string]string, bool) {
	md, ok := ctx.Value(outgoingKey{}).(map[string]string)
	return md, ok
}

// WithOutgoing sets metadata as value to the context and returns context as well as the metadata.
//
// If the context already carries outgoing metadata that map is returned as is,
// the caller is expected to be the only writer.
func WithOutgoing(ctx context.Context) (context.Context, map[string]string) {
	if md, ok := ctx.Value(outgoingKey{}).(map[string]string); ok {
		return ctx, md
	}

	md := make(map[string]string)
	ctx = context.WithValue(ctx, outgoingKey{}, md)

	return ctx, md
}
