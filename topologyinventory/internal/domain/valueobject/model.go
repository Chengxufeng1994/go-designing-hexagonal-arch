package valueobject

import (
	"errors"
	"fmt"
	"strings"
)

var ErrInvalidModel = errors.New("invalid model")

type Model string

const (
	ModelXYZ0001 Model = "XYZ0001"
	ModelXYZ0002 Model = "XYZ0002"
	ModelXYZ0003 Model = "XYZ0003"
	ModelXYZ0004 Model = "XYZ0004"
)

var validModels = map[Model]struct{}{
	ModelXYZ0001: {},
	ModelXYZ0002: {},
	ModelXYZ0003: {},
	ModelXYZ0004: {},
}

func NewModel(value string) (Model, error) {
	normalized := strings.ToUpper(strings.TrimSpace(value))
	if normalized == "" {
		return Model(""), ErrInvalidModel
	}

	model := Model(normalized)
	if _, ok := validModels[model]; !ok {
		return Model(""), ErrInvalidModel
	}

	return model, nil
}

func (m Model) Equal(other Model) bool {
	return m == other
}

func (m Model) String() string {
	return fmt.Sprintf("Model {\n  value = %s\n}", string(m))
}

func (m Model) Value() string {
	return string(m)
}
