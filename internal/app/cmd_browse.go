package app

import (
	"context"
	"errors"
	"flag"
	"net/url"
	"strings"

	"github.com/steipete/blucli/internal/bluos"
	"github.com/steipete/blucli/internal/output"
)

func cmdBrowse(ctx context.Context, out *output.Printer, target playerTarget, args []string) int {
	flags := flag.NewFlagSet("browse", flag.ContinueOnError)
	flags.SetOutput(out.Stderr())

	var key string
	var q string
	var withContext bool
	flags.StringVar(&key, "key", "", "browse key (required)")
	flags.StringVar(&q, "q", "", "search query (optional)")
	flags.BoolVar(&withContext, "context", false, "include context menu items")

	if !parseOptions(flags, args) {
		return 2
	}

	if strings.TrimSpace(key) == "" {
		out.Errorf("browse: missing --key")
		return 2
	}

	client := target.client(ctx, out)
	if client == nil {
		return 1
	}

	browse, err := client.Browse(ctx, bluos.BrowseOptions{Key: key, Q: q, WithContextMenuItems: withContext})
	if err != nil {
		out.Errorf("browse: %v", err)
		return 1
	}
	out.Print(browse)
	return 0
}

func cmdPlaylists(ctx context.Context, out *output.Printer, target playerTarget, args []string) int {
	flags := flag.NewFlagSet("playlists", flag.ContinueOnError)
	flags.SetOutput(out.Stderr())

	var service string
	var category string
	var expr string
	flags.StringVar(&service, "service", "", "service name (optional)")
	flags.StringVar(&category, "category", "", "category (optional)")
	flags.StringVar(&expr, "expr", "", "search expression (optional)")

	if !parseOptions(flags, args) {
		return 2
	}

	client := target.client(ctx, out)
	if client == nil {
		return 1
	}

	playlists, err := client.Playlists(ctx, bluos.PlaylistsOptions{Service: service, Category: category, Expr: expr})
	if err != nil {
		out.Errorf("playlists: %v", err)
		return 1
	}
	out.Print(playlists)
	return 0
}

func cmdInputs(ctx context.Context, out *output.Printer, target playerTarget, args []string) int {
	client := target.client(ctx, out)
	if client == nil {
		return 1
	}

	sub := ""
	if len(args) > 0 {
		sub = args[0]
	}
	switch sub {
	case "", "list":
		rb, err := client.RadioBrowse(ctx, bluos.RadioBrowseOptions{Service: "Capture"})
		if err != nil {
			out.Errorf("inputs: %v", err)
			return 1
		}
		out.Print(rb)
		return 0
	case "play":
		if len(args) < 2 || strings.TrimSpace(args[1]) == "" {
			out.Errorf("inputs play: missing id")
			return 2
		}
		rb, err := client.RadioBrowse(ctx, bluos.RadioBrowseOptions{Service: "Capture"})
		if err != nil {
			out.Errorf("inputs: %v", err)
			return 1
		}
		var found *bluos.RadioItem
		for i := range rb.Items {
			if rb.Items[i].ID == args[1] {
				found = &rb.Items[i]
				break
			}
		}
		if found == nil {
			out.Errorf("inputs play: unknown id %q", args[1])
			return 2
		}
		raw, err := url.QueryUnescape(found.URL)
		if err != nil {
			raw = found.URL
		}
		if err := client.Play(ctx, bluos.PlayOptions{URL: raw}); err != nil {
			if errors.Is(err, bluos.ErrDryRun) {
				return 0
			}
			out.Errorf("inputs play: %v", err)
			return 1
		}
		return 0
	default:
		out.Errorf("inputs: unknown subcommand %q (expected list|play)", sub)
		return 2
	}
}
