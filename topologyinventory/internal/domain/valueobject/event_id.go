package valueobject

import (
	"errors"
	"fmt"
	"strings"
)

var ErrInvalidEventID = errors.New("invalid event id")

type EventID struct {
	id string
}

func NewEventID(value string) (EventID, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return EventID{}, ErrInvalidEventID
	}

	return EventID{id: trimmed}, nil
}

func (e EventID) String() string {
	return fmt.Sprintf("EventID {\n  id = %s\n}", e.id)
}

func (e EventID) Value() string {
	return e.id
}
