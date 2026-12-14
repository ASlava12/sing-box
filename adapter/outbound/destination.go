package outbound

import (
	"slices"

	"github.com/sagernet/sing-box/adapter"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
)

// FakeIPDestination restores the domain only for TCP dial candidates that
// came from resolving this FakeIP destination during routing.
func FakeIPDestination(metadata *adapter.InboundContext, network string, destination M.Socksaddr) M.Socksaddr {
	if metadata != nil && metadata.FakeIP && N.NetworkName(network) == N.NetworkTCP &&
		metadata.Destination.IsDomain() && destination.IsIP() && destination.Port == metadata.Destination.Port &&
		slices.Contains(metadata.DestinationAddresses, destination.Addr) {
		return metadata.Destination
	}
	return destination
}
