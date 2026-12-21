package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/steipete/blucli/internal/bluos"
	"github.com/steipete/blucli/internal/config"
	"github.com/steipete/blucli/internal/discovery"
	"github.com/steipete/blucli/internal/output"
)

type playerTarget struct {
	cfg             config.Config
	cache           config.DiscoveryCache
	name            string
	discover        bool
	discoverTimeout time.Duration
	options         bluos.Options
}

func (t playerTarget) resolve(ctx context.Context, name string) (config.Device, error) {
	cfg, cache := t.cfg, t.cache
	allowDiscover, discoverTimeout := t.discover, t.discoverTimeout
	raw := strings.TrimSpace(name)
	if raw == "" {
		raw = strings.TrimSpace(os.Getenv("BLU_DEVICE"))
	}
	if raw == "" {
		raw = strings.TrimSpace(cfg.DefaultDevice)
	}

	if raw != "" {
		if resolved, ok := cfg.Aliases[raw]; ok {
			raw = resolved
		}
		if fromCache, ok := cache.Lookup(raw); ok {
			return fromCache, nil
		}

		if likelyNameArg(raw) {
			matches := cache.FindByName(raw)
			if len(matches) == 0 && allowDiscover {
				ctx, cancel := context.WithTimeout(ctx, discoverTimeout)
				defer cancel()

				devices, err := discovery.Discover(ctx)
				if err != nil && !errors.Is(err, context.DeadlineExceeded) {
					return config.Device{}, err
				}
				live := config.DiscoveryCache{Devices: playerDevices(devices)}
				matches = live.FindByName(raw)
			}
			if len(matches) == 1 {
				return matches[0], nil
			}
			if len(matches) > 1 {
				return config.Device{}, fmt.Errorf("ambiguous device name %q; matches: %s", raw, formatCandidates(matches))
			}
		}

		device, err := config.ParseDevice(raw)
		if err == nil {
			return device, nil
		}

		return config.Device{}, fmt.Errorf("unable to resolve %q (set --device or BLU_DEVICE)", raw)
	}

	if len(cache.Devices) == 1 {
		return cache.Devices[0], nil
	}

	if !allowDiscover {
		return config.Device{}, errors.New("no device selected")
	}

	ctx, cancel := context.WithTimeout(ctx, discoverTimeout)
	defer cancel()

	devices, err := discovery.Discover(ctx)
	if err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return config.Device{}, err
	}
	if len(devices) == 1 {
		return config.Device{ID: devices[0].ID, Host: devices[0].Host, Port: devices[0].Port}, nil
	}
	if len(devices) == 0 {
		return config.Device{}, errors.New("no devices discovered (run `blu devices` or set --device)")
	}
	return config.Device{}, fmt.Errorf("multiple devices discovered (%d); pick one with --device", len(devices))
}

func playerDevices(devices []discovery.Device) []config.Device {
	players := make([]config.Device, len(devices))
	for i, d := range devices {
		players[i] = config.Device{ID: d.ID, Host: d.Host, Port: d.Port, Name: d.Name, Type: d.Type}
	}
	return players
}

func likelyNameArg(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}
	if strings.ContainsAny(s, ":/") {
		return false
	}
	if strings.ContainsAny(s, " \t") {
		return true
	}
	return !strings.Contains(s, ".")
}

func formatCandidates(devices []config.Device) string {
	var parts []string
	for _, d := range devices {
		name := strings.TrimSpace(d.Name)
		if name == "" {
			name = d.ID
		}
		parts = append(parts, fmt.Sprintf("%s (%s:%d)", name, d.Host, d.Port))
	}
	return strings.Join(parts, ", ")
}

func (t playerTarget) client(ctx context.Context, out *output.Printer) *bluos.Client {
	device, err := t.resolve(ctx, t.name)
	if err != nil {
		out.Errorf("device: %v", err)
		return nil
	}
	return bluos.NewClient(device.BaseURL(), t.options)
}
