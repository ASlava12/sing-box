package outbound

import (
	"net/netip"
	"testing"

	"github.com/sagernet/sing-box/adapter"
	M "github.com/sagernet/sing/common/metadata"
)

func TestFakeIPDestination(t *testing.T) {
	address := netip.MustParseAddr("192.0.2.1")
	domain := M.Socksaddr{Fqdn: "service.example", Port: 443}
	ip := M.SocksaddrFrom(address, 443)
	metadata := adapter.InboundContext{Destination: domain, DestinationAddresses: []netip.Addr{address}, FakeIP: true}
	for _, tt := range []struct {
		name        string
		metadata    adapter.InboundContext
		destination M.Socksaddr
		network     string
		want        M.Socksaddr
	}{
		{"fakeip resolved", metadata, ip, "tcp", domain},
		{"udp", metadata, ip, "udp", ip},
		{"different address", metadata, M.SocksaddrFrom(netip.MustParseAddr("192.0.2.2"), 443), "tcp", M.SocksaddrFrom(netip.MustParseAddr("192.0.2.2"), 443)},
		{"different port", metadata, M.SocksaddrFrom(address, 80), "tcp", M.SocksaddrFrom(address, 80)},
		{"ordinary IP", adapter.InboundContext{Destination: domain, DestinationAddresses: []netip.Addr{address}}, ip, "tcp", ip},
		{"domain already preserved", metadata, domain, "tcp", domain},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := FakeIPDestination(&tt.metadata, tt.network, tt.destination); got != tt.want {
				t.Fatalf("got %s, want %s", got, tt.want)
			}
		})
	}
}
