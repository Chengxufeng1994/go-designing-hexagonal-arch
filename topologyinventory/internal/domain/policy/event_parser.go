package policy

import (
	"time"

	"topologyinventory/internal/domain/valueobject"
)

const eventTimestampLayout = "15:04:05.000000"

var eventTimestampLocation = time.UTC

type EventParser interface {
	ParseEvent(event string) (ParsedEventFields, error)
}

type ParsedEventFields struct {
	Timestamp time.Time
	ID        valueobject.EventID
	Protocol  valueobject.Protocol
	Activity  valueobject.Activity
}
