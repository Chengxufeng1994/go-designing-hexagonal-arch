package data

type RouterTypeRecord string

func (rt RouterTypeRecord) Value() string {
	return string(rt)
}
