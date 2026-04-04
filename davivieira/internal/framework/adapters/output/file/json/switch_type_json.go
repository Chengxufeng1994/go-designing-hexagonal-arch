package jsondto

type SwitchType string

func (st SwitchType) Value() string {
	return string(st)
}
