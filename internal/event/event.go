package event

import "time"

type Event struct {
	ID          string
	WebhookID   string
	Payload     []byte
	Status      string
	CreatedAt   time.Time
	DeliveredAt *time.Time
	ErrorCount  int
}
