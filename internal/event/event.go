package event

import (
	"encoding/json"
	"time"
)

type Status string

const (
	StatusPending   Status = "pending"
	StatusDelivered Status = "delivered"
	StatusFailed    Status = "failed"
)

type Event struct {
	ID          string
	WebhookID   string
	Payload     json.RawMessage
	Status      Status
	CreatedAt   time.Time
	DeliveredAt *time.Time
	ErrorCount  int
}
