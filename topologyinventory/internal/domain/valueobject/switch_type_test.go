package valueobject_test

import (
	"testing"

	"topologyinventory/internal/domain/valueobject"
)

func TestNewSwitchType(t *testing.T) {
	tests := []struct {
		name           string
		value          string
		wantErr        error
		wantValue      string
		wantStringRepr string
	}{
		{
			name:           "creates value object",
			value:          "layer 2",
			wantValue:      "LAYER 2",
			wantStringRepr: "SwitchType {\n  value = LAYER 2\n}",
		},
		{
			name:    "rejects invalid value",
			value:   "distribution",
			wantErr: valueobject.ErrInvalidSwitchType,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			switchType, err := valueobject.NewSwitchType(tt.value)
			if err != tt.wantErr {
				t.Fatalf("expected err %v, got %v", tt.wantErr, err)
			}

			if tt.wantErr != nil {
				return
			}

			if switchType.Value() != tt.wantValue {
				t.Fatalf("expected %q, got %q", tt.wantValue, switchType.Value())
			}

			if switchType.String() != tt.wantStringRepr {
				t.Fatalf("unexpected pretty string %q", switchType.String())
			}
		})
	}
}
