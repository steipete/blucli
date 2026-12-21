package app

import (
	"context"
	"errors"

	"github.com/steipete/blucli/internal/bluos"
	"github.com/steipete/blucli/internal/config"
	"github.com/steipete/blucli/internal/output"
)

func cmdSpotify(ctx context.Context, out *output.Printer, paths config.PathSet, target playerTarget, args []string) int {
	if len(args) == 0 {
		out.Errorf("spotify: missing subcommand (login|logout|open|devices|search|play)")
		return 2
	}

	cfg, httpTimeout := target.cfg, target.options.Timeout
	switch args[0] {
	case "login":
		return cmdSpotifyLogin(ctx, out, paths, cfg, httpTimeout, args[1:])
	case "logout":
		cfg.Spotify.Token = config.SpotifyToken{}
		if err := config.SaveConfig(paths.ConfigPath, cfg); err != nil {
			out.Errorf("spotify logout: %v", err)
			return 1
		}
		return 0
	case "open":
		client := target.client(ctx, out)
		if client == nil {
			return 1
		}
		if err := client.Play(ctx, bluos.PlayOptions{URL: "Spotify:play"}); err != nil {
			if errors.Is(err, bluos.ErrDryRun) {
				return 0
			}
			out.Errorf("spotify open: %v", err)
			return 1
		}
		return 0
	case "devices":
		return cmdSpotifyDevices(ctx, out, paths, cfg, httpTimeout, args[1:])
	case "search":
		return cmdSpotifySearch(ctx, out, paths, cfg, httpTimeout, args[1:])
	case "play":
		return cmdSpotifyPlay(ctx, out, paths, target, args[1:])
	default:
		out.Errorf("spotify: unknown subcommand %q (expected login|logout|open|devices|search|play)", args[0])
		return 2
	}
}
