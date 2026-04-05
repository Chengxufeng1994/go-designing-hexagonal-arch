package valueobject

import (
	"errors"
	"fmt"
	"strings"
)

var ErrInvalidVendor = errors.New("invalid vendor")

type Vendor string

const (
	VendorCisco   Vendor = "CISCO"
	VendorNetgear Vendor = "NETGEAR"
	VendorHP      Vendor = "HP"
	VendorTPLink  Vendor = "TPLINK"
	VendorDLink   Vendor = "DLINK"
	VendorJuniper Vendor = "JUNIPER"
)

var validVendors = map[Vendor]struct{}{
	VendorCisco:   {},
	VendorNetgear: {},
	VendorHP:      {},
	VendorTPLink:  {},
	VendorDLink:   {},
	VendorJuniper: {},
}

func NewVendor(value string) (Vendor, error) {
	normalized := strings.ToUpper(strings.TrimSpace(value))
	if normalized == "" {
		return Vendor(""), ErrInvalidVendor
	}

	vendor := Vendor(normalized)
	if _, ok := validVendors[vendor]; !ok {
		return Vendor(""), ErrInvalidVendor
	}

	return vendor, nil
}

func (v Vendor) Equal(other Vendor) bool {
	return v == other
}

func (v Vendor) String() string {
	return fmt.Sprintf("Vendor {\n  value = %s\n}", string(v))
}

func (v Vendor) Value() string {
	return string(v)
}
