package jsondto

type Protocol string

func (p Protocol) Value() string {
	return string(p)
}
