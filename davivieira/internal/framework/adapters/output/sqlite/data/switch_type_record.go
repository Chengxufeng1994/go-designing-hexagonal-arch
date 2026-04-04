package data

type SwitchTypeRecord string

func (st SwitchTypeRecord) Value() string {
	return string(st)
}
