package http

import (
	"net/netip"
	"testing"

	"github.com/sagernet/sing-box/adapter"
	M "github.com/sagernet/sing/common/metadata"
)

func TestConnectDestination(t *testing.T) {
	address := netip.MustParseAddr("192.0.2.1")
	domain := M.Socksaddr{Fqdn: "service.example", Port: 443}
	ip := M.SocksaddrFrom(address, 443)
	metadata := adapter.InboundContext{Destination: domain, DestinationAddresses: []netip.Addr{address}, FakeIP: true}
	for _, tt := range []struct {
		name        string
		metadata    adapter.InboundContext
		destination M.Socksaddr
		preserve    bool
		want        M.Socksaddr
	}{
		{"fakeip resolved", metadata, ip, true, domain},
		{"disabled", metadata, ip, false, ip},
		{"different address", metadata, M.SocksaddrFrom(netip.MustParseAddr("192.0.2.2"), 443), true, M.SocksaddrFrom(netip.MustParseAddr("192.0.2.2"), 443)},
		{"different port", metadata, M.SocksaddrFrom(address, 80), true, M.SocksaddrFrom(address, 80)},
		{"ordinary IP", adapter.InboundContext{Destination: domain, DestinationAddresses: []netip.Addr{address}}, ip, true, ip},
		{"domain already preserved", metadata, domain, true, domain},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := connectDestination(&tt.metadata, tt.destination, tt.preserve); got != tt.want {
				t.Fatalf("got %s, want %s", got, tt.want)
			}
		})
	}
}
