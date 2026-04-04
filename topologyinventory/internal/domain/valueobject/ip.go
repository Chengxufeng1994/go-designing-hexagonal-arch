package valueobject

import (
	"errors"
	"fmt"
)

var ErrInvalidIP = errors.New("invalid ip")

type IP struct {
	Address  string
	Protocol Protocol
}

func NewIP(address string) (IP, error) {
	if address == "" {
		return IP{}, ErrInvalidIP
	}

	protocol := ProtocolIPV6
	if len(address) <= 15 {
		protocol = ProtocolIPV4
	}

	return IP{
		Address:  address,
		Protocol: protocol,
	}, nil
}

func (ip IP) String() string {
	return fmt.Sprintf(
		"IP {\n  address = %s\n  protocol = %s\n}",
		ip.Address,
		ip.Protocol.String(),
	)
}

func (ip IP) Value() string {
	return ip.Address
}
