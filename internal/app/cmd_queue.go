package app

import (
	"context"
	"errors"
	"strings"

	"github.com/steipete/blucli/internal/bluos"
	"github.com/steipete/blucli/internal/output"
)

func cmdQueue(ctx context.Context, out *output.Printer, target playerTarget, args []string) int {
	var opts bluos.PlaylistOptions
	var sub []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		key, raw, inline := strings.Cut(arg, "=")
		if !inline && (key == "-start" || key == "-end") {
			key = "-" + key
		}
		if key != "--start" && key != "--end" {
			sub = append(sub, arg)
			continue
		}
		if !inline {
			i++
			if i == len(args) {
				out.Errorf("queue: %s requires value", key)
				return 2
			}
			raw = args[i]
		}
		value, err := output.ParseIntInRange(raw, 0, 1<<30)
		if err != nil {
			out.Errorf("queue: %s: %v", key, err)
			return 2
		}
		if key == "--start" {
			opts.Start = &value
		} else {
			opts.End = &value
		}
	}

	if len(sub) == 0 {
		out.Errorf("queue: missing subcommand (list|clear|delete|move|save)")
		return 2
	}

	client := target.client(ctx, out)
	if client == nil {
		return 1
	}

	switch sub[0] {
	case "list":
		pl, err := client.Playlist(ctx, opts)
		if err != nil {
			out.Errorf("queue list: %v", err)
			return 1
		}
		out.Print(pl)
		return 0
	case "clear":
		pl, err := client.Clear(ctx)
		if errors.Is(err, bluos.ErrDryRun) {
			return 0
		}
		if err != nil {
			out.Errorf("queue clear: %v", err)
			return 1
		}
		out.Print(pl)
		return 0
	case "delete":
		if len(sub) < 2 {
			out.Errorf("queue delete: missing id")
			return 2
		}
		id, err := output.ParseIntInRange(sub[1], 0, 1<<30)
		if err != nil {
			out.Errorf("queue delete: %v", err)
			return 2
		}
		pl, err := client.Delete(ctx, id)
		if errors.Is(err, bluos.ErrDryRun) {
			return 0
		}
		if err != nil {
			out.Errorf("queue delete: %v", err)
			return 1
		}
		out.Print(pl)
		return 0
	case "move":
		if len(sub) < 3 {
			out.Errorf("queue move: usage: queue move <old> <new>")
			return 2
		}
		oldID, err := output.ParseIntInRange(sub[1], 0, 1<<30)
		if err != nil {
			out.Errorf("queue move: %v", err)
			return 2
		}
		newID, err := output.ParseIntInRange(sub[2], 0, 1<<30)
		if err != nil {
			out.Errorf("queue move: %v", err)
			return 2
		}
		pl, err := client.Move(ctx, oldID, newID)
		if errors.Is(err, bluos.ErrDryRun) {
			return 0
		}
		if err != nil {
			out.Errorf("queue move: %v", err)
			return 1
		}
		out.Print(pl)
		return 0
	case "save":
		if len(sub) < 2 {
			out.Errorf("queue save: missing name")
			return 2
		}
		name := strings.Join(sub[1:], " ")
		name = strings.TrimSpace(name)
		if name == "" {
			out.Errorf("queue save: missing name")
			return 2
		}
		resp, err := client.Save(ctx, name)
		if errors.Is(err, bluos.ErrDryRun) {
			return 0
		}
		if err != nil {
			out.Errorf("queue save: %v", err)
			return 1
		}
		out.Print(resp)
		return 0
	default:
		out.Errorf("queue: unknown subcommand %q", sub[0])
		return 2
	}
}
