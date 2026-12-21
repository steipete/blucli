package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/steipete/blucli/internal/bluos"
	"github.com/steipete/blucli/internal/output"
)

func cmdWatch(ctx context.Context, out *output.Printer, target playerTarget, args []string) int {
	if len(args) == 0 {
		out.Errorf("watch: missing type (status|sync)")
		return 2
	}

	target.options.Timeout = max(target.options.Timeout, 40*time.Second)
	client := target.client(ctx, out)
	if client == nil {
		return 1
	}

	switch args[0] {
	case "status":
		return watchStatus(ctx, out, client)
	case "sync":
		return watchSync(ctx, out, client)
	default:
		out.Errorf("watch: unknown type %q (expected status|sync)", args[0])
		return 2
	}
}

func watchStatus(ctx context.Context, out *output.Printer, client *bluos.Client) int {
	var lastETag string
	for {
		select {
		case <-ctx.Done():
			return 0
		default:
		}

		status, err := client.Status(ctx, bluos.StatusOptions{TimeoutSeconds: 30, ETag: lastETag})
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			continue
		}
		if err != nil {
			out.Errorf("watch status: %v", err)
			return 1
		}
		if status.ETag == "" || status.ETag != lastETag {
			lastETag = status.ETag
			out.Print(status)
		}
	}
}

func watchSync(ctx context.Context, out *output.Printer, client *bluos.Client) int {
	var lastETag string
	for {
		select {
		case <-ctx.Done():
			return 0
		default:
		}

		sync, err := client.SyncStatus(ctx, bluos.StatusOptions{TimeoutSeconds: 30, ETag: lastETag})
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			continue
		}
		if err != nil {
			out.Errorf("watch sync: %v", err)
			return 1
		}
		if sync.ETag == "" || sync.ETag != lastETag {
			lastETag = sync.ETag
			out.Print(sync)
		}
	}
}

func cmdSleep(ctx context.Context, out *output.Printer, target playerTarget) int {
	client := target.client(ctx, out)
	if client == nil {
		return 1
	}
	minutes, err := client.Sleep(ctx)
	if errors.Is(err, bluos.ErrDryRun) {
		return 0
	}
	if err != nil {
		out.Errorf("sleep: %v", err)
		return 1
	}
	fmt.Fprintln(out.Stdout(), minutes)
	return 0
}
