package valueobject_test

import (
	"errors"
	"testing"

	"topologyinventory/internal/domain/valueobject"
)

func TestNewVendor(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantValue string
		wantErr   error
	}{
		{
			name:      "normalizes valid vendor",
			input:     "cisco",
			wantValue: "CISCO",
		},
		{
			name:    "rejects invalid vendor",
			input:   "unknown",
			wantErr: valueobject.ErrInvalidVendor,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			vendor, err := valueobject.NewVendor(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected err %v, got %v", tt.wantErr, err)
			}

			if tt.wantErr != nil {
				return
			}

			if vendor.Value() != tt.wantValue {
				t.Fatalf("expected vendor %q, got %q", tt.wantValue, vendor.Value())
			}

			if !vendor.Equal(valueobject.Vendor(tt.wantValue)) {
				t.Fatalf("expected vendor equality for %q", tt.wantValue)
			}
		})
	}
}
