package data

type SwitchRecord struct {
	SwitchID   string
	RouterID   *string
	SwitchType SwitchTypeRecord
	Vendor     VendorRecord
	Model      ModelRecord
	Address    IPRecord
	Location   LocationRecord
	Networks   []NetworkRecord
}
