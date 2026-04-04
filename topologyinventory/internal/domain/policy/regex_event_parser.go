package policy

import (
	"regexp"
	"strings"
	"time"

	"topologyinventory/internal/domain/valueobject"
)

type RegexEventParser struct{}

func (RegexEventParser) ParseEvent(event string) (ParsedEventFields, error) {
	regex := `\S+`
	pattern := regexp.MustCompile(regex)
	fields := pattern.FindAllString(event, -1)

	if len(fields) < 6 {
		return ParsedEventFields{}, valueobject.ErrInvalidParsePolicyType
	}

	timestamp, err := time.ParseInLocation(
		eventTimestampLayout,
		fields[0],
		eventTimestampLocation,
	)
	if err != nil {
		return ParsedEventFields{}, err
	}

	eventID, err := valueobject.NewEventID(fields[5])
	if err != nil {
		return ParsedEventFields{}, err
	}

	protocol, err := valueobject.NewProtocol(fields[1])
	if err != nil {
		return ParsedEventFields{}, err
	}

	return ParsedEventFields{
		Timestamp: timestamp,
		ID:        eventID,
		Protocol:  protocol,
		Activity:  valueobject.NewActivity(fields[2], strings.TrimSuffix(fields[4], ":")),
	}, nil
}
