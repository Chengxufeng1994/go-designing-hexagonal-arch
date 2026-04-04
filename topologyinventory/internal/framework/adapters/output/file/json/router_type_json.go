package jsondto

type RouterType string

func (rt RouterType) Value() string {
	return string(rt)
}
