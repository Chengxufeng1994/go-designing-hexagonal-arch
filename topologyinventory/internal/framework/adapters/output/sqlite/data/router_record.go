package data

type RouterRecord struct {
	RouterID       string
	RouterType     RouterTypeRecord
	ParentRouterID *string
	Vendor         VendorRecord
	Model          ModelRecord
	Address        IPRecord
	Location       LocationRecord
	Routers        []RouterRecord
	Switches       []SwitchRecord
}
