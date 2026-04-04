package valueobject

import (
	"errors"
	"fmt"
	"strings"
)

var ErrInvalidRouterType = errors.New("invalid router type")

type RouterType string

const (
	RouterTypeCore RouterType = "CORE"
	RouterTypeEdge RouterType = "EDGE"
)

var validRouterTypes = map[RouterType]struct{}{
	RouterTypeCore: {},
	RouterTypeEdge: {},
}

func NewRouterType(value string) (RouterType, error) {
	normalized := strings.ToUpper(strings.TrimSpace(value))
	if normalized == "" {
		return RouterType(""), ErrInvalidRouterType
	}

	routerType := RouterType(normalized)
	if _, ok := validRouterTypes[routerType]; !ok {
		return RouterType(""), ErrInvalidRouterType
	}

	return routerType, nil
}

func (rt RouterType) Equal(other RouterType) bool {
	return rt == other
}

func (rt RouterType) String() string {
	return fmt.Sprintf("RouterType {\n  value = %s\n}", string(rt))
}

func (rt RouterType) Value() string {
	return string(rt)
}
