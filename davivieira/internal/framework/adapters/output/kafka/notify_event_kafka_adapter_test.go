package kafka

import (
	"errors"
	"testing"
)

type stubKafkaEventProducer struct {
	events []string
	err    error
}

func (s *stubKafkaEventProducer) Send(event string) error {
	if s.err != nil {
		return s.err
	}

	s.events = append(s.events, event)

	return nil
}

type stubKafkaEventConsumer struct {
	event       string
	err         error
	receiveCall int
}

func (s *stubKafkaEventConsumer) Receive() (string, error) {
	s.receiveCall++

	if s.err != nil {
		return "", s.err
	}

	return s.event, nil
}

type stubEventBroadcaster struct {
	events []string
	err    error
}

func (s *stubEventBroadcaster) Broadcast(event string) error {
	if s.err != nil {
		return s.err
	}

	s.events = append(s.events, event)

	return nil
}

func TestNotifyEventKafkaAdapterSendEvent(t *testing.T) {
	t.Run("publishes consumes and broadcasts the event", func(t *testing.T) {
		producer := &stubKafkaEventProducer{}
		consumer := &stubKafkaEventConsumer{
			event: "Adding Marketing network to router ca23800e-9b5a-11eb-a8b3-0242ac130003",
		}
		broadcaster := &stubEventBroadcaster{}
		adapter := newNotifyEventKafkaAdapter(producer, consumer, broadcaster)

		err := adapter.SendEvent("Adding Marketing network to router ca23800e-9b5a-11eb-a8b3-0242ac130003")
		if err != nil {
			t.Fatalf("SendEvent() error = %v", err)
		}

		if len(producer.events) != 1 {
			t.Fatalf("expected 1 published event, got %d", len(producer.events))
		}

		if producer.events[0] != "Adding Marketing network to router ca23800e-9b5a-11eb-a8b3-0242ac130003" {
			t.Fatalf("unexpected published event %q", producer.events[0])
		}

		if consumer.receiveCall != 1 {
			t.Fatalf("expected consumer to be called once, got %d", consumer.receiveCall)
		}

		if len(broadcaster.events) != 1 {
			t.Fatalf("expected 1 broadcast event, got %d", len(broadcaster.events))
		}

		if broadcaster.events[0] != "Adding Marketing network to router ca23800e-9b5a-11eb-a8b3-0242ac130003" {
			t.Fatalf("unexpected broadcast event %q", broadcaster.events[0])
		}
	})

	t.Run("returns publish error without consuming", func(t *testing.T) {
		publishErr := errors.New("publish failed")
		producer := &stubKafkaEventProducer{err: publishErr}
		consumer := &stubKafkaEventConsumer{}
		broadcaster := &stubEventBroadcaster{}
		adapter := newNotifyEventKafkaAdapter(producer, consumer, broadcaster)

		err := adapter.SendEvent("Adding Marketing network to router ca23800e-9b5a-11eb-a8b3-0242ac130003")
		if !errors.Is(err, publishErr) {
			t.Fatalf("expected publish error %v, got %v", publishErr, err)
		}

		if consumer.receiveCall != 0 {
			t.Fatalf("expected consumer not to be called, got %d", consumer.receiveCall)
		}

		if len(broadcaster.events) != 0 {
			t.Fatalf("expected no broadcast events, got %d", len(broadcaster.events))
		}
	})

	t.Run("returns consume error without broadcasting", func(t *testing.T) {
		consumeErr := errors.New("consume failed")
		producer := &stubKafkaEventProducer{}
		consumer := &stubKafkaEventConsumer{err: consumeErr}
		broadcaster := &stubEventBroadcaster{}
		adapter := newNotifyEventKafkaAdapter(producer, consumer, broadcaster)

		err := adapter.SendEvent("Adding Marketing network to router ca23800e-9b5a-11eb-a8b3-0242ac130003")
		if !errors.Is(err, consumeErr) {
			t.Fatalf("expected consume error %v, got %v", consumeErr, err)
		}

		if len(broadcaster.events) != 0 {
			t.Fatalf("expected no broadcast events, got %d", len(broadcaster.events))
		}
	})

	t.Run("returns broadcast error", func(t *testing.T) {
		broadcastErr := errors.New("broadcast failed")
		producer := &stubKafkaEventProducer{}
		consumer := &stubKafkaEventConsumer{
			event: "Adding Marketing network to router ca23800e-9b5a-11eb-a8b3-0242ac130003",
		}
		broadcaster := &stubEventBroadcaster{err: broadcastErr}
		adapter := newNotifyEventKafkaAdapter(producer, consumer, broadcaster)

		err := adapter.SendEvent("Adding Marketing network to router ca23800e-9b5a-11eb-a8b3-0242ac130003")
		if !errors.Is(err, broadcastErr) {
			t.Fatalf("expected broadcast error %v, got %v", broadcastErr, err)
		}
	})
}
