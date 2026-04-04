package data

type ProtocolRecord string

func (p ProtocolRecord) Value() string {
	return string(p)
}
