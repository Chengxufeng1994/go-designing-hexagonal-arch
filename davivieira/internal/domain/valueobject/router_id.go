package valueobject

import (
	"errors"

	"github.com/google/uuid"
)

var ErrInvalidRouterID = errors.New("invalid router id")

type RouterID = uuid.UUID

func NewRouterID(value string) (RouterID, error) {
	routerID, err := uuid.Parse(value)
	if err != nil {
		return RouterID{}, ErrInvalidRouterID
	}

	return routerID, nil
}
