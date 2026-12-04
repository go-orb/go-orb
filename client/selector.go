package client

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"

	"github.com/go-orb/go-orb/registry"
)

// SelectorFunc get's executed by client.SelectNode which get it's info's from client.ResolveService.
type SelectorFunc func(
	ctx context.Context,
	service string,
	nodes []registry.ServiceNode,
) (registry.ServiceNode, error)

// ErrNoNodes happens when a selector gets an empty node list.
var ErrNoNodes = errors.New("no nodes available to select from")

// SelectRandomNode selects a random node.
func SelectRandomNode(
	_ context.Context,
	service string,
	nodes []registry.ServiceNode,
) (registry.ServiceNode, error) {
	if len(nodes) == 0 {
		return registry.ServiceNode{}, fmt.Errorf("%w: %s", ErrNoNodes, service)
	}

	rInt, err := rand.Int(rand.Reader, big.NewInt(int64(len(nodes))))
	if err != nil {
		return registry.ServiceNode{}, err
	}

	return nodes[rInt.Int64()], nil
}
