package valueobject_test

import (
	"testing"

	"topologyinventory/internal/domain/valueobject"
)

func TestNewParsePolicyType(t *testing.T) {
	tests := []struct {
		name           string
		value          string
		wantErr        error
		wantValue      string
		wantStringRepr string
	}{
		{
			name:           "creates regex policy type",
			value:          "regex",
			wantValue:      "REGEX",
			wantStringRepr: "ParsePolicyType {\n  value = REGEX\n}",
		},
		{
			name:    "rejects invalid value",
			value:   "json",
			wantErr: valueobject.ErrInvalidParsePolicyType,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsePolicyType, err := valueobject.NewParsePolicyType(tt.value)
			if err != tt.wantErr {
				t.Fatalf("expected err %v, got %v", tt.wantErr, err)
			}

			if tt.wantErr != nil {
				return
			}

			if parsePolicyType.Value() != tt.wantValue {
				t.Fatalf("expected %q, got %q", tt.wantValue, parsePolicyType.Value())
			}

			if parsePolicyType.String() != tt.wantStringRepr {
				t.Fatalf("unexpected pretty string %q", parsePolicyType.String())
			}
		})
	}
}
