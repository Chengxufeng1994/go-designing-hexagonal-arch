package service_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/service"
	"topologyinventory/internal/domain/valueobject"
)

func TestEventSearch(t *testing.T) {
	tests := []struct {
		name       string
		eventsFile string
		policyType string
		wantLen    int
		wantFirst  entity.Event
		wantErr    error
	}{
		{
			name:       "retrieves parsed regex events from testdata",
			eventsFile: filepath.Join("..", "..", "..", "testdata", "events.txt"),
			policyType: "REGEX",
			wantLen:    2,
			wantFirst: entity.NewEvent(
				time.Date(0, time.January, 1, 0, 44, 6, 906367000, time.UTC),
				mustEventID(t, "64865+"),
				valueobject.ProtocolIPV6,
				valueobject.NewActivity("casanova.58183", "menuvivofibra.br.domain"),
			),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			policyType, _ := valueobject.NewParsePolicyType(tt.policyType)
			eventSearch := service.EventSearch{}
			content, err := os.ReadFile(tt.eventsFile)
			if err != nil {
				t.Fatalf("ReadFile() error = %v", err)
			}
			eventsInput := strings.Split(strings.TrimSpace(string(content)), "\n")

			events, err := eventSearch.RetrieveEvents(eventsInput, policyType)
			if err != tt.wantErr {
				t.Fatalf("expected err %v, got %v", tt.wantErr, err)
			}

			if tt.wantErr != nil {
				return
			}

			if len(events) != tt.wantLen {
				t.Fatalf("expected %d events, got %d", tt.wantLen, len(events))
			}

			if !events[0].Equal(tt.wantFirst) {
				t.Fatalf("expected first event %v, got %v", tt.wantFirst, events[0])
			}
		})
	}
}

func mustEventID(t *testing.T, value string) valueobject.EventID {
	t.Helper()
	eventID, err := valueobject.NewEventID(value)
	if err != nil {
		t.Fatalf("NewEventID() error = %v", err)
	}
	return eventID
}
