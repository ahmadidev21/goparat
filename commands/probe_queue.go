package commands

import (
	"context"
	"flag"
	"fmt"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/queue"

	"app/jobs"
)

type ProbeQueue struct {
	force bool
}

func (*ProbeQueue) Name() string {
	return "queue:probe"
}

func (*ProbeQueue) Description() string {
	return "Dispatch a test job to the queue"
}

func (cmd *ProbeQueue) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&cmd.force, "force", false, "Force the test job")
}

func (cmd *ProbeQueue) Run(ctx context.Context, c *console.Console) error {
	cfg := config.From(ctx)

	fmt.Printf("Queue Default: %s\n", cfg.Queue.Default)

	q := queue.From(ctx)

	fmt.Printf("Queue Default Connection: %s\n", q.DefaultConnection())
	fmt.Printf("Queue Delays: %v\n", q.Delays(""))

	jobID, err := queue.Dispatch(ctx, jobs.QueueProbe{
		Message: "Hello from Laravel Go Queue!",
	})
	if err != nil {
		return err
	}

	fmt.Printf("Dispatched Job ID: %q\n", jobID)

	c.Success("QueueProbe dispatched successfully.")
	return nil
}
