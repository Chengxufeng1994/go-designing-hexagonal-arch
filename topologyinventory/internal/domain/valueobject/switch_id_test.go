package valueobject_test

import (
	"testing"

	"topologyinventory/internal/domain/valueobject"
)

func TestNewSwitchID(t *testing.T) {
	tests := []struct {
		name     string
		value    string
		wantErr  error
		wantUUID string
	}{
		{
			name:     "creates value object",
			value:    "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",
			wantUUID: "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",
		},
		{
			name:    "rejects invalid uuid",
			value:   "switch-01",
			wantErr: valueobject.ErrInvalidSwitchID,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			switchID, err := valueobject.NewSwitchID(tt.value)
			if err != tt.wantErr {
				t.Fatalf("expected err %v, got %v", tt.wantErr, err)
			}

			if tt.wantErr != nil {
				return
			}

			if switchID.String() != tt.wantUUID {
				t.Fatalf("unexpected switch uuid %q", switchID.String())
			}
		})
	}
}
