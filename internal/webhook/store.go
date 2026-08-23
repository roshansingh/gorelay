package webhook

import (
	"context"
)

type Store interface {
	CreateWebhook(ctx context.Context, webhook *Webhook) error
}
