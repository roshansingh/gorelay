package webhook

import "time"

type Webhook struct {
	ID        string
	URL       string
	CreatedAt time.Time
}
