package data

type ModelRecord string

func (m ModelRecord) Value() string {
	return string(m)
}
