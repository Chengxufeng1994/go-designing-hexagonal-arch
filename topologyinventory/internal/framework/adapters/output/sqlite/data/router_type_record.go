package data

type RouterTypeRecord string

const (
	RouterTypeRecordEdge RouterTypeRecord = "EDGE"
	RouterTypeRecordCore RouterTypeRecord = "CORE"
)

func (rt RouterTypeRecord) Value() string {
	return string(rt)
}
