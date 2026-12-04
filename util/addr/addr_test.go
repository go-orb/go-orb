package addr

import (
	"net"
	"testing"
)

func TestGetAddressIPv6(t *testing.T) {
	got, err := GetAddress("[2001:db8::1]:8080")
	if err != nil {
		t.Fatalf("GetAddress IPv6: %v", err)
	}

	if want := "[2001:db8::1]:8080"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestValidateAddressHostnamePrefix(t *testing.T) {
	err := ValidateAddress("127.0.0.1.nip.io:8080")
	if err != nil {
		t.Fatalf("expected valid hostname, got error: %v", err)
	}
}

func TestHostPortIPv6(t *testing.T) {
	if got, want := HostPort("::1", 0), "[::1]:0"; got != want {
		t.Fatalf("HostPort(::1, 0) = %q, want %q", got, want)
	}

	if got, want := HostPort("[::1]", 8080), "[::1]:8080"; got != want {
		t.Fatalf("HostPort([::1], 8080) = %q, want %q", got, want)
	}
}

func TestFindIPSkipsLinkLocalAndUnspecified(t *testing.T) {
	linkLocal := &net.IPAddr{IP: net.ParseIP("fe80::1")}
	unspec := &net.IPAddr{IP: net.ParseIP("0.0.0.0")}
	loopback := &net.IPAddr{IP: net.ParseIP("127.0.0.1")}

	got, err := FindIP([]net.Addr{unspec, linkLocal, loopback})
	if err != nil {
		t.Fatalf("FindIP: %v", err)
	}

	if !got.Equal(loopback.IP) {
		t.Fatalf("got %v, want %v", got, loopback.IP)
	}
}
