package domain

type RouterID struct {
	value string
}

func NewRouterID(value string) (RouterID, error) {
	if value == "" {
		return RouterID{}, ErrInvalidRouterID
	}

	return RouterID{value: value}, nil
}

func (r RouterID) String() string {
	return r.value
}
