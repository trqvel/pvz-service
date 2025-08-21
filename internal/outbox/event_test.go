package outbox

import (
	"encoding/json"
	"testing"
)

func TestBuild(t *testing.T) {
	data, err := Build("order_accepted", "courier", "0", "123", "42", "accepted")
	if err != nil {
		t.Fatalf("Build returned error: %v", err)
	}

	var ev OrderEvent
	if err := json.Unmarshal(data, &ev); err != nil {
		t.Fatalf("invalid json: %v", err)
	}

	if ev.EventType != "order_accepted" {
		t.Errorf("want event_type=order_accepted, got %s", ev.EventType)
	}
	if ev.Actor.Type != "courier" || ev.Actor.ID != "0" {
		t.Errorf("unexpected actor: %+v", ev.Actor)
	}
	if ev.Order.ID != "123" || ev.Order.UserID != "42" || ev.Order.Status != "accepted" {
		t.Errorf("unexpected order: %+v", ev.Order)
	}
	if ev.Source != "pvz-api" {
		t.Errorf("unexpected source: %s", ev.Source)
	}
	if ev.EventID == "" {
		t.Error("event_id is empty")
	}
	if ev.Timestamp.IsZero() {
		t.Error("timestamp is zero")
	}
}
