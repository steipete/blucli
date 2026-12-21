package app

import (
	"context"
	"errors"

	"github.com/steipete/blucli/internal/bluos"
	"github.com/steipete/blucli/internal/output"
)

func cmdVolume(ctx context.Context, out *output.Printer, target playerTarget, args []string) int {
	if len(args) == 0 {
		out.Errorf("volume: missing subcommand (get|set|up|down)")
		return 2
	}

	client := target.client(ctx, out)
	if client == nil {
		return 1
	}

	switch args[0] {
	case "get":
		status, err := client.Status(ctx, bluos.StatusOptions{})
		if err != nil {
			out.Errorf("status: %v", err)
			return 1
		}
		out.Print(map[string]any{"volume": status.Volume, "db": status.DB, "mute": status.Mute})
		return 0
	case "set":
		if len(args) < 2 {
			out.Errorf("volume set: missing level")
			return 2
		}
		level, err := output.ParseIntInRange(args[1], 0, 100)
		if err != nil {
			out.Errorf("volume set: %v", err)
			return 2
		}
		if err := client.VolumeSet(ctx, bluos.VolumeSetOptions{Level: level, TellSlaves: true}); err != nil {
			if errors.Is(err, bluos.ErrDryRun) {
				return 0
			}
			out.Errorf("volume set: %v", err)
			return 1
		}
		return 0
	case "up", "down":
		delta := 2
		if args[0] == "down" {
			delta = -delta
		}
		err := client.VolumeDeltaDB(ctx, bluos.VolumeDeltaDBOptions{DeltaDB: delta, TellSlaves: true})
		if err != nil && !errors.Is(err, bluos.ErrDryRun) {
			out.Errorf("volume %s: %v", args[0], err)
			return 1
		}
		return 0
	default:
		out.Errorf("volume: unknown subcommand %q", args[0])
		return 2
	}
}
