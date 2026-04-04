package valueobject

import (
	"errors"
	"fmt"
	"strings"
)

var ErrInvalidParsePolicyType = errors.New("invalid parse policy type")

type ParsePolicyType string

const (
	ParsePolicyTypeRegex ParsePolicyType = "REGEX"
	ParsePolicyTypeSplit ParsePolicyType = "SPLIT"
)

var validParsePolicyTypes = map[ParsePolicyType]struct{}{
	ParsePolicyTypeRegex: {},
	ParsePolicyTypeSplit: {},
}

func NewParsePolicyType(value string) (ParsePolicyType, error) {
	normalized := ParsePolicyType(strings.ToUpper(strings.TrimSpace(value)))
	if _, ok := validParsePolicyTypes[normalized]; !ok {
		return "", ErrInvalidParsePolicyType
	}

	return normalized, nil
}

func (p ParsePolicyType) String() string {
	return fmt.Sprintf("ParsePolicyType {\n  value = %s\n}", string(p))
}

func (p ParsePolicyType) Value() string {
	return string(p)
}
