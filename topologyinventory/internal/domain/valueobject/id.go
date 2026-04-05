package valueobject

import (
	"errors"

	"github.com/google/uuid"
)

var ErrInvalidID = errors.New("invalid id")

type ID = uuid.UUID

func NewID(value string) (ID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return ID{}, ErrInvalidID
	}

	return id, nil
}
