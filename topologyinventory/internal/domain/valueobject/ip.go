package valueobject

import (
	"errors"
	"fmt"
)

var ErrEmptyIPAddress = errors.New("empty IP address")

type IP struct {
	IPAddress string
	Protocol  Protocol
}

func NewIP(address string) (IP, error) {
	if address == "" {
		return IP{}, ErrEmptyIPAddress
	}

	protocol := ProtocolIPV6
	if len(address) <= 15 {
		protocol = ProtocolIPV4
	}

	return IP{
		IPAddress: address,
		Protocol:  protocol,
	}, nil
}

func (ip IP) String() string {
	return fmt.Sprintf(
		"IP {\n  address = %s\n  protocol = %s\n}",
		ip.IPAddress,
		ip.Protocol.String(),
	)
}

func (ip IP) Value() string {
	return ip.IPAddress
}
