package kafka

const (
	OffsetResetEarliest = "earliest"
	OffsetResetLatest   = "latest"
	DefaultBroker       = "localhost:9094"
	DefaultGroupID      = "consumerGroup1"
	DefaultClientID     = "hexagonal-client"
	DefaultTopicName    = "topology-inventory-events"
	DefaultOffsetReset  = OffsetResetEarliest
)

const DefaultMaxNoMessageFoundCount = 100

func DefaultConfig() Config {
	return Config{
		Brokers:                []string{DefaultBroker},
		GroupID:                DefaultGroupID,
		ClientID:               DefaultClientID,
		TopicName:              DefaultTopicName,
		OffsetReset:            DefaultOffsetReset,
		MaxNoMessageFoundCount: DefaultMaxNoMessageFoundCount,
	}
}
