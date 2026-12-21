package app

import (
	"context"
	"errors"
	"time"

	"github.com/steipete/blucli/internal/config"
	"github.com/steipete/blucli/internal/discovery"
	"github.com/steipete/blucli/internal/output"
)

func cmdDevices(ctx context.Context, out *output.Printer, paths config.PathSet, cache config.DiscoveryCache, discoverTimeout time.Duration) int {
	ctx, cancel := context.WithTimeout(ctx, discoverTimeout)
	defer cancel()

	devices, err := discovery.Discover(ctx)
	if err != nil && !errors.Is(err, context.DeadlineExceeded) {
		out.Errorf("discover: %v", err)
		return 1
	}

	newCache := config.NewDiscoveryCache(time.Now(), playerDevices(devices))
	if err := config.SaveDiscoveryCache(paths.CachePath, newCache); err != nil {
		out.Errorf("cache write: %v", err)
		return 1
	}

	if len(devices) == 0 && len(cache.Devices) > 0 {
		out.Warnf("no devices discovered; cache has %d devices (run with longer --discover-timeout)", len(cache.Devices))
	}

	out.Print(devices)
	return 0
}
