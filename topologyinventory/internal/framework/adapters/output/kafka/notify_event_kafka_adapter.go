package kafka

import (
	"context"
	"errors"
	"time"

	outputport "topologyinventory/internal/application/ports/output"
	kafkago "github.com/segmentio/kafka-go"
)

const (
	eventTimeout = 5 * time.Second
)

var _ outputport.NotifyEventOutputPort = (*NotifyEventKafkaAdapter)(nil)

type Config struct {
	Brokers                []string
	GroupID                string
	ClientID               string
	TopicName              string
	OffsetReset            string
	MaxNoMessageFoundCount int
}

type eventProducer interface {
	Send(event string) error
}

type eventConsumer interface {
	Receive() (string, error)
}

type eventBroadcaster interface {
	Broadcast(event string) error
}

type NotifyEventKafkaAdapter struct {
	producer    eventProducer
	consumer    eventConsumer
	broadcaster eventBroadcaster
}

func NewNotifyEventKafkaAdapter(
	config Config,
	broadcaster eventBroadcaster,
) *NotifyEventKafkaAdapter {
	return newNotifyEventKafkaAdapter(
		newKafkaEventProducer(config),
		newKafkaEventConsumer(config),
		broadcaster,
	)
}

func newNotifyEventKafkaAdapter(
	producer eventProducer,
	consumer eventConsumer,
	broadcaster eventBroadcaster,
) *NotifyEventKafkaAdapter {
	return &NotifyEventKafkaAdapter{
		producer:    producer,
		consumer:    consumer,
		broadcaster: broadcaster,
	}
}

func (a *NotifyEventKafkaAdapter) SendEvent(event string) error {
	if err := a.producer.Send(event); err != nil {
		return err
	}

	consumedEvent, err := a.consumer.Receive()
	if err != nil {
		return err
	}

	return a.broadcaster.Broadcast(consumedEvent)
}

type kafkaEventProducer struct {
	writer *kafkago.Writer
}

func newKafkaEventProducer(config Config) *kafkaEventProducer {
	return &kafkaEventProducer{
		writer: &kafkago.Writer{
			Addr:     kafkago.TCP(config.Brokers...),
			Topic:    config.TopicName,
			Balancer: &kafkago.LeastBytes{},
			Transport: &kafkago.Transport{
				ClientID: config.ClientID,
			},
		},
	}
}

func (p *kafkaEventProducer) Send(event string) error {
	ctx, cancel := context.WithTimeout(context.Background(), eventTimeout)
	defer cancel()

	return p.writer.WriteMessages(
		ctx,
		kafkago.Message{
			Value: []byte(event),
		},
	)
}

type kafkaEventConsumer struct {
	reader                 *kafkago.Reader
	maxNoMessageFoundCount int
}

func newKafkaEventConsumer(config Config) *kafkaEventConsumer {
	return &kafkaEventConsumer{
		maxNoMessageFoundCount: config.MaxNoMessageFoundCount,
		reader: kafkago.NewReader(kafkago.ReaderConfig{
			Brokers:     config.Brokers,
			GroupID:     config.GroupID,
			Topic:       config.TopicName,
			StartOffset: startOffset(config.OffsetReset),
			Dialer: &kafkago.Dialer{
				ClientID: config.ClientID,
				Timeout:  eventTimeout,
			},
		}),
	}
}

func (c *kafkaEventConsumer) Receive() (string, error) {
	maxAttempts := c.maxNoMessageFoundCount
	if maxAttempts <= 0 {
		maxAttempts = 1
	}

	for attempt := 0; attempt < maxAttempts; attempt++ {
		ctx, cancel := context.WithTimeout(context.Background(), eventTimeout)
		message, err := c.reader.ReadMessage(ctx)
		cancel()
		if err == nil {
			return string(message.Value), nil
		}

		if !errors.Is(err, context.DeadlineExceeded) {
			return "", err
		}
	}

	return "", context.DeadlineExceeded
}

func startOffset(offsetReset string) int64 {
	if offsetReset == OffsetResetEarliest {
		return kafkago.FirstOffset
	}

	return kafkago.LastOffset
}
