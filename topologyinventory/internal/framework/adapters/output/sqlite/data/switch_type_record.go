package data

type SwitchTypeRecord string

const (
	SwitchTypeRecordLayer2 SwitchTypeRecord = "LAYER 2"
	SwitchTypeRecordLayer3 SwitchTypeRecord = "LAYER 3"
)

func (st SwitchTypeRecord) Value() string {
	return string(st)
}
