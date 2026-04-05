package valueobject

import (
	"errors"
	"fmt"
	"strings"
)

var ErrInvalidProtocolValue = errors.New("invalid protocol value")

type Protocol string

const (
	ProtocolIPV4 Protocol = "IPv4"
	ProtocolIPV6 Protocol = "IPv6"
)

var validProtocols = map[Protocol]struct{}{
	ProtocolIPV4: {},
	ProtocolIPV6: {},
}

func NewProtocol(value string) (Protocol, error) {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "IP", "IPV4":
		return ProtocolIPV4, nil
	case "IP6", "IPV6":
		return ProtocolIPV6, nil
	}

	protocol := Protocol(value)
	if _, exists := validProtocols[protocol]; !exists {
		return "", ErrInvalidProtocolValue
	}

	return protocol, nil
}

func (p Protocol) String() string {
	return fmt.Sprintf("Protocol {\n  value = %s\n}", string(p))
}

func (p Protocol) Value() string {
	return string(p)
}
