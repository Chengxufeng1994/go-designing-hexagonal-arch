package valueobject_test

import (
	"testing"

	"topologyinventory/internal/domain/valueobject"
)

func TestNewIPCreatesValueObject(t *testing.T) {
	tests := []struct {
		name           string
		address        string
		wantValue      string
		wantProtocol   valueobject.Protocol
		wantStringRepr string
	}{
		{
			name:           "creates ipv4 value object",
			address:        "192.168.0.10",
			wantValue:      "192.168.0.10",
			wantProtocol:   valueobject.ProtocolIPV4,
			wantStringRepr: "IP {\n  address = 192.168.0.10\n  protocol = Protocol {\n  value = IPv4\n}\n}",
		},
		{
			name:         "infers ipv6 for longer address",
			address:      "2001:0db8:85a3:0000:0000:8a2e:0370:7334",
			wantValue:    "2001:0db8:85a3:0000:0000:8a2e:0370:7334",
			wantProtocol: valueobject.ProtocolIPV6,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ip, err := valueobject.NewIP(tt.address)
			if err != nil {
				t.Fatalf("NewIP() error = %v", err)
			}

			if ip.Value() != tt.wantValue {
				t.Fatalf("expected %q, got %q", tt.wantValue, ip.Value())
			}

			if ip.Protocol != tt.wantProtocol {
				t.Fatalf("expected %q, got %q", tt.wantProtocol.Value(), ip.Protocol.Value())
			}

			if tt.wantStringRepr != "" && ip.String() != tt.wantStringRepr {
				t.Fatalf("unexpected pretty string %q", ip.String())
			}
		})
	}
}
