package valueobject

import (
	"errors"
	"fmt"
)

var ErrInvalidCIDR = errors.New("invalid cidr")

type Network struct {
	Address IP
	Name    string
	Cidr    int
}

func NewNetwork(address IP, name string, cidr int) (Network, error) {
	if cidr < 1 || cidr > 32 {
		return Network{}, ErrInvalidCIDR
	}

	return Network{
		Address: address,
		Name:    name,
		Cidr:    cidr,
	}, nil
}

func (n Network) String() string {
	return fmt.Sprintf(
		"Network {\n  address = %s\n  name = %s\n  cidr = %d\n}",
		n.Address.String(),
		n.Name,
		n.Cidr,
	)
}
