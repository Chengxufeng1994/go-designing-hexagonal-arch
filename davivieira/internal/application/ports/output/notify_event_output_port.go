package output

type NotifyEventOutputPort interface {
	SendEvent(event string) error
}
