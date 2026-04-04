package valueobject

import (
	"errors"
	"fmt"
	"strings"
)

var ErrInvalidSwitchType = errors.New("invalid switch type")

type SwitchType string

const (
	SwitchTypeLayer2 SwitchType = "LAYER 2"
	SwitchTypeLayer3 SwitchType = "LAYER 3"
)

var validSwitchTypes = map[SwitchType]struct{}{
	SwitchTypeLayer2: {},
	SwitchTypeLayer3: {},
}

func NewSwitchType(value string) (SwitchType, error) {
	normalized := strings.ToUpper(strings.TrimSpace(value))
	switchType := SwitchType(normalized)
	if _, ok := validSwitchTypes[switchType]; !ok {
		return SwitchType(""), ErrInvalidSwitchType
	}

	return switchType, nil
}

func (s SwitchType) String() string {
	return fmt.Sprintf("SwitchType {\n  value = %s\n}", string(s))
}

func (s SwitchType) Value() string {
	return string(s)
}
