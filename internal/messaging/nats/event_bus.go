package nats

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/nats-io/nats.go"

	"github.com/DARREN-2000/ai-hypervisor-platform/internal/models"
)

type EventBus struct {
	conn          *nats.Conn
	mu            sync.Mutex
	subscriptions map[chan *models.Event]*nats.Subscription
}

func NewEventBus(conn *nats.Conn) *EventBus {
	return &EventBus{
		conn:          conn,
		subscriptions: make(map[chan *models.Event]*nats.Subscription),
	}
}

func (e *EventBus) Publish(ctx context.Context, event *models.Event) error {
	if event == nil {
		return fmt.Errorf("cannot publish nil event")
	}

	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}

	subject := fmt.Sprintf("aihypervisor.events.%s", event.Type)

	if err := e.conn.Publish(subject, data); err != nil {
		return fmt.Errorf("publish to nats: %w", err)
	}

	return nil
}

func (e *EventBus) Subscribe(ctx context.Context, eventType models.EventType) (chan *models.Event, error) {
	ch := make(chan *models.Event, 100)

	subject := fmt.Sprintf("aihypervisor.events.%s", eventType)

	sub, err := e.conn.Subscribe(subject, func(msg *nats.Msg) {
		var event models.Event
		if err := json.Unmarshal(msg.Data, &event); err != nil {
			return // Ignore unmarshal errors in the background
		}

		select {
		case ch <- &event:
		default:
			// Channel is full, drop event to prevent blocking NATS
		}
	})

	if err != nil {
		close(ch)
		return nil, fmt.Errorf("subscribe to nats: %w", err)
	}

	e.mu.Lock()
	e.subscriptions[ch] = sub
	e.mu.Unlock()

	return ch, nil
}

func (e *EventBus) Unsubscribe(ctx context.Context, ch chan *models.Event) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	sub, ok := e.subscriptions[ch]
	if !ok {
		return fmt.Errorf("subscription not found for channel")
	}

	if err := sub.Unsubscribe(); err != nil {
		return fmt.Errorf("unsubscribe from nats: %w", err)
	}

	delete(e.subscriptions, ch)
	close(ch)

	return nil
}
