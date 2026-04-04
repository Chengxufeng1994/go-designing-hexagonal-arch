package entity

import (
	"time"

	"topologyinventory/internal/domain/policy"
	"topologyinventory/internal/domain/valueobject"
)

type Event struct {
	Timestamp time.Time
	ID        valueobject.EventID
	Protocol  valueobject.Protocol
	Activity  valueobject.Activity
}

func NewEvent(
	timestamp time.Time,
	id valueobject.EventID,
	protocol valueobject.Protocol,
	activity valueobject.Activity,
) Event {
	return Event{
		Timestamp: timestamp,
		ID:        id,
		Protocol:  protocol,
		Activity:  activity,
	}
}

func ParseEvent(unparsedEvent string, policyType valueobject.ParsePolicyType) (Event, error) {
	var parser policy.EventParser

	switch policyType {
	case valueobject.ParsePolicyTypeRegex:
		parser = policy.RegexEventParser{}
	case valueobject.ParsePolicyTypeSplit:
		parser = policy.SplitEventParser{}
	default:
		return Event{}, valueobject.ErrInvalidParsePolicyType
	}

	fields, err := parser.ParseEvent(unparsedEvent)
	if err != nil {
		return Event{}, err
	}

	return NewEvent(fields.Timestamp, fields.ID, fields.Protocol, fields.Activity), nil
}

func (e Event) Compare(other Event) int {
	switch {
	case e.Timestamp.Before(other.Timestamp):
		return -1
	case e.Timestamp.After(other.Timestamp):
		return 1
	default:
		return 0
	}
}

func (e Event) Equal(other Event) bool {
	return e.Timestamp.Equal(other.Timestamp) &&
		e.ID == other.ID &&
		e.Protocol == other.Protocol &&
		e.Activity == other.Activity
}
