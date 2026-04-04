package service

import (
	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
)

type EventSearch struct{}

func (EventSearch) RetrieveEvents(
	unparsedEvents []string,
	policyType valueobject.ParsePolicyType,
) ([]entity.Event, error) {
	parsedEvents := make([]entity.Event, 0, len(unparsedEvents))

	for _, unparsedEvent := range unparsedEvents {
		event, err := entity.ParseEvent(unparsedEvent, policyType)
		if err != nil {
			return nil, err
		}

		parsedEvents = append(parsedEvents, event)
	}

	return parsedEvents, nil
}
