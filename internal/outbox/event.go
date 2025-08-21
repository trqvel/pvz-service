package outbox

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

// OrderEvent — JSON-сообщение, публикуемое в Kafka.
type OrderEvent struct {
	EventID   string    `json:"event_id"`
	EventType string    `json:"event_type"`
	Timestamp time.Time `json:"timestamp"`
	Actor     struct {
		Type string `json:"type"`
		ID   string `json:"id"`
	} `json:"actor"`
	Order struct {
		ID     string `json:"id"`
		UserID string `json:"user_id"`
		Status string `json:"status"`
	} `json:"order"`
	Source string `json:"source"`
}

// Build формирует событие и возвращает сериализованный JSON.
func Build(eventType, actorType, actorID, orderID, userID, status string) ([]byte, error) {
	ev := OrderEvent{
		EventID:   uuid.NewString(),
		EventType: eventType,
		Timestamp: time.Now().UTC(),
		Source:    "pvz-api",
	}
	ev.Actor.Type = actorType
	ev.Actor.ID = actorID
	ev.Order.ID = orderID
	ev.Order.UserID = userID
	ev.Order.Status = status
	return json.Marshal(ev)
}

// Validate — формальная валидация полей события.
func Validate(b []byte) error {
	var ev OrderEvent
	if err := json.Unmarshal(b, &ev); err != nil {
		return err
	}
	if _, err := uuid.Parse(ev.EventID); err != nil {
		return errors.New("event_id is not a valid UUID")
	}
	if ev.Timestamp.IsZero() || ev.Timestamp.Location() != time.UTC {
		return errors.New("timestamp must be in UTC")
	}
	if ev.Actor.Type != "client" && ev.Actor.Type != "courier" {
		return errors.New("actor.type must be client or courier")
	}
	if ev.Actor.ID == "" || ev.Order.ID == "" || ev.Order.UserID == "" {
		return errors.New("actor.id, order.id, order.user_id are required")
	}
	if ev.Source != "pvz-api" {
		return errors.New("source must be pvz-api")
	}

	switch ev.Order.Status {
	case "issued":
		if !contains(ev.EventType, "issued") {
			return errors.New("event_type must reflect issued")
		}
	case "returned":
		if !contains(ev.EventType, "returned") {
			return errors.New("event_type must reflect returned")
		}
	case "completed":
		if !(contains(ev.EventType, "courier") || contains(ev.EventType, "completed")) {
			return errors.New("event_type must reflect courier/completed")
		}
	case "new":
		if !contains(ev.EventType, "accepted") && !contains(ev.EventType, "created") {
			return errors.New("event_type must reflect accepted/created")
		}
	}
	return nil
}

func contains(s, sub string) bool {
	return index(s, sub) >= 0
}

func index(s, sub string) int {
	if len(sub) == 0 {
		return 0
	}
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
