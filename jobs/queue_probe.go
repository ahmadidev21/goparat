
package jobs

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/storage"
)

type QueueProbe struct {
	Message string
}

func (j QueueProbe) Handle(ctx context.Context) error {
	content := fmt.Sprintf(
		"Message: %s\nExecuted At: %s\n",
		j.Message,
		time.Now().Format(time.RFC3339),
	)

	return storage.Put(ctx, "queue-test.log", []byte(content))
}
