package data

type VendorRecord string

func (v VendorRecord) Value() string {
	return string(v)
}
