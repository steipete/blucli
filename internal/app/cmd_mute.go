package app

import (
	"context"
	"errors"

	"github.com/steipete/blucli/internal/bluos"
	"github.com/steipete/blucli/internal/output"
)

func cmdMute(ctx context.Context, out *output.Printer, target playerTarget, args []string) int {
	if len(args) == 0 {
		out.Errorf("mute: missing subcommand (on|off|toggle)")
		return 2
	}

	client := target.client(ctx, out)
	if client == nil {
		return 1
	}

	mute := args[0] == "on"
	switch args[0] {
	case "on", "off":
	case "toggle":
		status, err := client.Status(ctx, bluos.StatusOptions{})
		if err != nil {
			out.Errorf("status: %v", err)
			return 1
		}
		mute = !bool(status.Mute)
	default:
		out.Errorf("mute: unknown subcommand %q", args[0])
		return 2
	}
	err := client.VolumeMute(ctx, bluos.VolumeMuteOptions{Mute: mute, TellSlaves: true})
	if err != nil && !errors.Is(err, bluos.ErrDryRun) {
		out.Errorf("mute %s: %v", args[0], err)
		return 1
	}
	return 0
}
