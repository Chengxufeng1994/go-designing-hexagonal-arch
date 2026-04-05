package valueobject

import (
	"errors"
	"fmt"
)

var ErrInvalidCIDR = errors.New("invalid CIDR value")

type Network struct {
	NetworkAddress IP
	NetworkName    string
	NetworkCidr    int
}

func NewNetwork(address IP, name string, cidr int) (Network, error) {
	if cidr < 1 || cidr > 32 {
		return Network{}, ErrInvalidCIDR
	}

	return Network{
		NetworkAddress: address,
		NetworkName:    name,
		NetworkCidr:    cidr,
	}, nil
}

func (n Network) String() string {
	return fmt.Sprintf(
		"Network {\n  address = %s\n  name = %s\n  cidr = %d\n}",
		n.NetworkAddress.String(),
		n.NetworkName,
		n.NetworkCidr,
	)
}
