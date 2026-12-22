package app

import (
	"context"
	"errors"
	"flag"
	"strings"

	"github.com/steipete/blucli/internal/bluos"
	"github.com/steipete/blucli/internal/output"
)

func cmdPlayback(ctx context.Context, out *output.Printer, target playerTarget, verb string, args []string) int {
	client := target.client(ctx, out)
	if client == nil {
		return 1
	}

	if verb != "play" && len(args) > 0 {
		out.Errorf("%s: unexpected args: %q", verb, strings.Join(args, " "))
		return 2
	}
	var err error
	switch verb {
	case "play":
		flags := flag.NewFlagSet("play", flag.ContinueOnError)
		flags.SetOutput(out.Stderr())

		var playURL string
		var seekSeconds int
		var id int
		flags.StringVar(&playURL, "url", "", "play URL (stream)")
		flags.IntVar(&seekSeconds, "seek", 0, "seek seconds")
		flags.IntVar(&id, "id", 0, "play id")

		if !parseOptions(flags, args) {
			return 2
		}
		rest := flags.Args()
		if playURL == "" && len(rest) > 0 {
			playURL = strings.Join(rest, " ")
			playURL = strings.TrimSpace(playURL)
			if playURL == "" {
				out.Errorf("play: URL must not be blank")
				return 2
			}
		} else if playURL != "" && len(rest) > 0 {
			out.Errorf("play: unexpected args: %q", strings.Join(rest, " "))
			return 2
		}
		opts := bluos.PlayOptions{URL: playURL}
		flags.Visit(func(f *flag.Flag) {
			switch f.Name {
			case "seek":
				opts.SeekSeconds = &seekSeconds
			case "id":
				opts.ID = &id
			}
		})
		err = client.Play(ctx, opts)
	case "pause":
		err = client.Pause(ctx, bluos.PauseOptions{})
	case "stop":
		err = client.Stop(ctx)
	case "next":
		err = client.Skip(ctx)
	case "prev":
		err = client.Back(ctx)
	default:
		out.Errorf("unknown playback command: %q", verb)
		return 2
	}

	if errors.Is(err, bluos.ErrDryRun) {
		return 0
	}
	if err != nil {
		out.Errorf("%s: %v", verb, err)
		return 1
	}
	return 0
}

func cmdShuffle(ctx context.Context, out *output.Printer, target playerTarget, args []string) int {
	if len(args) == 0 {
		out.Errorf("shuffle: missing arg (on|off)")
		return 2
	}

	client := target.client(ctx, out)
	if client == nil {
		return 1
	}

	if args[0] != "on" && args[0] != "off" {
		out.Errorf("shuffle: unknown arg %q (expected on|off)", args[0])
		return 2
	}
	if err := client.Shuffle(ctx, args[0] == "on"); err != nil && !errors.Is(err, bluos.ErrDryRun) {
		out.Errorf("shuffle %s: %v", args[0], err)
		return 1
	}
	return 0
}

func cmdRepeat(ctx context.Context, out *output.Printer, target playerTarget, args []string) int {
	if len(args) == 0 {
		out.Errorf("repeat: missing arg (off|track|queue)")
		return 2
	}

	client := target.client(ctx, out)
	if client == nil {
		return 1
	}

	state, ok := map[string]int{
		"queue": 0,
		"track": 1,
		"off":   2,
	}[args[0]]
	if !ok {
		out.Errorf("repeat: unknown arg %q (expected off|track|queue)", args[0])
		return 2
	}

	if err := client.Repeat(ctx, state); err != nil {
		if errors.Is(err, bluos.ErrDryRun) {
			return 0
		}
		out.Errorf("repeat: %v", err)
		return 1
	}
	return 0
}
