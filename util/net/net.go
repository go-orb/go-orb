// Package net provides net utilities.
package net

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
)

// ErrNoCertificates happens when a TLS config has no way to get a certificate,
// it is the same condition tls.Listen refuses to start on.
var ErrNoCertificates = errors.New("tls: neither Certificates, GetCertificate, nor GetConfigForClient set in the config")

// Listen will open a net listener on the specified network and address.
//
// It listens with context.Background(), use ListenContext to be able to cancel
// while the listener is being set up.
func Listen(network, addr string, tlsConf *tls.Config) (net.Listener, error) {
	return ListenContext(context.Background(), network, addr, tlsConf)
}

// ListenContext will open a net listener on the specified network and address.
//
// If tlsConf is given the listener is wrapped in a TLS listener.
func ListenContext(ctx context.Context, network, addr string, tlsConf *tls.Config) (net.Listener, error) {
	if tlsConf != nil && len(tlsConf.Certificates) == 0 &&
		tlsConf.GetCertificate == nil && tlsConf.GetConfigForClient == nil {
		return nil, ErrNoCertificates
	}

	lc := &net.ListenConfig{}

	listener, err := lc.Listen(ctx, network, addr)
	if err != nil {
		return nil, err
	}

	if tlsConf != nil {
		return tls.NewListener(listener, tlsConf), nil
	}

	return listener, nil
}
