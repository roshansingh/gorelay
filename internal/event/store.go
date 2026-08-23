package event

import "context"

type Store interface {
	CreateEvent(ctx context.Context, event *Event) error
}
