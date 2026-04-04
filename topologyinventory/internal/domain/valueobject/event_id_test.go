package valueobject_test

import (
	"testing"

	"topologyinventory/internal/domain/valueobject"
)

func TestNewEventID(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantErr error
		wantID  string
	}{
		{
			name:   "creates string event id",
			value:  "64865+",
			wantID: "64865+",
		},
		{
			name:    "rejects blank event id",
			value:   "   ",
			wantErr: valueobject.ErrInvalidEventID,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			eventID, err := valueobject.NewEventID(tt.value)
			if err != tt.wantErr {
				t.Fatalf("expected err %v, got %v", tt.wantErr, err)
			}

			if tt.wantErr != nil {
				return
			}

			if eventID.Value() != tt.wantID {
				t.Fatalf("unexpected event id %q", eventID.Value())
			}
		})
	}
}
