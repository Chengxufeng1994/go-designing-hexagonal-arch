package valueobject

import (
	"errors"

	"github.com/google/uuid"
)

var ErrInvalidSwitchID = errors.New("invalid switch id")

type SwitchID = uuid.UUID

func NewSwitchID(value string) (SwitchID, error) {
	switchID, err := uuid.Parse(value)
	if err != nil {
		return SwitchID{}, ErrInvalidSwitchID
	}

	return switchID, nil
}
