package entity_test

import (
	"testing"
	"time"

	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
)

func TestEvent(t *testing.T) {
	timestamp1 := time.Date(2026, time.April, 4, 10, 0, 0, 0, time.UTC)
	timestamp2 := time.Date(2026, time.April, 4, 11, 0, 0, 0, time.UTC)
	eventID1, _ := valueobject.NewEventID("64865+")
	eventID2, _ := valueobject.NewEventID("64865")
	activity1 := valueobject.NewActivity("router-01", "switch-01")
	activity2 := valueobject.NewActivity("router-02", "switch-02")

	tests := []struct {
		name        string
		event       entity.Event
		other       entity.Event
		wantCompare int
		wantEqual   bool
	}{
		{
			name:        "equal events compare to zero",
			event:       entity.NewEvent(timestamp1, eventID1, valueobject.ProtocolIPV4, activity1),
			other:       entity.NewEvent(timestamp1, eventID1, valueobject.ProtocolIPV4, activity1),
			wantCompare: 0,
			wantEqual:   true,
		},
		{
			name:        "earlier event compares lower",
			event:       entity.NewEvent(timestamp1, eventID1, valueobject.ProtocolIPV4, activity1),
			other:       entity.NewEvent(timestamp2, eventID2, valueobject.ProtocolIPV6, activity2),
			wantCompare: -1,
			wantEqual:   false,
		},
		{
			name:        "later event compares higher",
			event:       entity.NewEvent(timestamp2, eventID2, valueobject.ProtocolIPV6, activity2),
			other:       entity.NewEvent(timestamp1, eventID1, valueobject.ProtocolIPV4, activity1),
			wantCompare: 1,
			wantEqual:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.event.Compare(tt.other); got != tt.wantCompare {
				t.Fatalf("expected compare %d, got %d", tt.wantCompare, got)
			}

			if got := tt.event.Equal(tt.other); got != tt.wantEqual {
				t.Fatalf("expected equal %t, got %t", tt.wantEqual, got)
			}
		})
	}
}
