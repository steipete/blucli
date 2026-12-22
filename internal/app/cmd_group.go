package app

import (
	"context"
	"errors"
	"strings"

	"github.com/steipete/blucli/internal/bluos"
	"github.com/steipete/blucli/internal/output"
)

func cmdGroup(ctx context.Context, out *output.Printer, target playerTarget, args []string) int {
	var groupName string
	subArgs := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--name":
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "--") {
				out.Errorf("group: --name requires value")
				return 2
			}
			groupName = args[i+1]
			i++
		case strings.HasPrefix(args[i], "--name="):
			groupName = strings.TrimPrefix(args[i], "--name=")
		default:
			subArgs = append(subArgs, args[i])
			continue
		}
		if strings.TrimSpace(groupName) == "" {
			out.Errorf("group: --name requires a non-empty value")
			return 2
		}
	}

	if len(subArgs) == 0 {
		out.Errorf("group: missing subcommand (status|add|remove)")
		return 2
	}

	client := target.client(ctx, out)
	if client == nil {
		return 1
	}

	switch subArgs[0] {
	case "status":
		sync, err := client.SyncStatus(ctx, bluos.StatusOptions{})
		if err != nil {
			out.Errorf("syncstatus: %v", err)
			return 1
		}
		out.Print(sync)
		return 0
	case "add", "remove":
		action := subArgs[0]
		if len(subArgs) < 2 || strings.TrimSpace(subArgs[1]) == "" {
			out.Errorf("group %s: missing slave (host[:port] or alias)", action)
			return 2
		}
		slave, err := target.resolve(ctx, subArgs[1])
		if err != nil {
			out.Errorf("group %s: %v", action, err)
			return 1
		}
		if action == "add" {
			err = client.AddSlave(ctx, bluos.AddSlaveOptions{SlaveHost: slave.Host, SlavePort: slave.Port, GroupName: groupName})
		} else {
			err = client.RemoveSlave(ctx, bluos.RemoveSlaveOptions{SlaveHost: slave.Host, SlavePort: slave.Port})
		}
		if err != nil && !errors.Is(err, bluos.ErrDryRun) {
			out.Errorf("group %s: %v", action, err)
			return 1
		}
		return 0
	default:
		out.Errorf("group: unknown subcommand %q", subArgs[0])
		return 2
	}
}
