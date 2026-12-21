package discovery

import (
	"context"
	"errors"
	"net"
	"strconv"
	"strings"
	"sync"

	"github.com/grandcat/zeroconf"
)

type Device struct {
	ID      string `json:"id"`
	Host    string `json:"host"`
	Port    int    `json:"port"`
	Name    string `json:"name,omitempty"`
	Type    string `json:"type"`
	Version string `json:"version,omitempty"`
	Source  string `json:"source,omitempty"`
}

var serviceTypes = []string{"musc", "musp", "musz", "mush"}

type DiscoverFunc func(context.Context) ([]Device, error)

type (
	mdnsOverrideKey struct{}
	lsdpOverrideKey struct{}
)

func WithMDNSOverride(ctx context.Context, fn DiscoverFunc) context.Context {
	return context.WithValue(ctx, mdnsOverrideKey{}, fn)
}

func WithLSDPOverride(ctx context.Context, fn DiscoverFunc) context.Context {
	return context.WithValue(ctx, lsdpOverrideKey{}, fn)
}

func Discover(ctx context.Context) ([]Device, error) {
	var (
		mdnsDevices []Device
		lsdpDevices []Device
		mdnsErr     error
		lsdpErr     error
	)

	mdnsFn, _ := ctx.Value(mdnsOverrideKey{}).(DiscoverFunc)
	if mdnsFn == nil {
		mdnsFn = discoverMDNS
	}
	lsdpFn, _ := ctx.Value(lsdpOverrideKey{}).(DiscoverFunc)
	if lsdpFn == nil {
		lsdpFn = discoverLSDP
	}

	var wg sync.WaitGroup
	wg.Go(func() { mdnsDevices, mdnsErr = mdnsFn(ctx) })
	wg.Go(func() { lsdpDevices, lsdpErr = lsdpFn(ctx) })
	wg.Wait()

	// Prefer returning an error only if both mechanisms fail.
	if mdnsErr != nil && lsdpErr != nil {
		return nil, errors.Join(mdnsErr, lsdpErr)
	}

	seen := map[string]Device{}
	for _, d := range mdnsDevices {
		seen[d.ID] = d
	}
	for _, d := range lsdpDevices {
		if existing, ok := seen[d.ID]; ok {
			if existing.Version == "" && d.Version != "" {
				existing.Version = d.Version
			}
			if existing.Type == "" && d.Type != "" {
				existing.Type = d.Type
			}
			if existing.Source == "" {
				existing.Source = d.Source
			} else if d.Source != "" && !strings.Contains(existing.Source, d.Source) {
				existing.Source = existing.Source + "+" + d.Source
			}
			seen[d.ID] = existing
			continue
		}
		seen[d.ID] = d
	}

	return devicesFromMap(seen), nil
}

func discoverMDNS(ctx context.Context) ([]Device, error) {
	var resolverErr error
	out := make(chan *zeroconf.ServiceEntry, 64)

	var wg sync.WaitGroup
	for _, t := range serviceTypes {
		resolver, err := zeroconf.NewResolver(nil)
		if err != nil {
			// keep going; LSDP may still work
			resolverErr = errors.Join(resolverErr, err)
			continue
		}

		entries := make(chan *zeroconf.ServiceEntry, 32)
		if err := resolver.Browse(ctx, "_"+t+"._tcp", "local.", entries); err != nil {
			resolverErr = errors.Join(resolverErr, err)
			continue
		}

		wg.Go(func() {
			for entry := range entries {
				select {
				case <-ctx.Done():
					return
				case out <- entry:
				}
			}
		})
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	seen := map[string]Device{}

	for entry := range out {
		if entry == nil {
			continue
		}
		device, ok := deviceFromEntry(entry)
		if !ok {
			continue
		}
		device.Source = "mdns"
		if existing, exists := seen[device.ID]; exists {
			if existing.Version == "" && device.Version != "" {
				existing.Version = device.Version
				seen[device.ID] = existing
			}
			continue
		}
		seen[device.ID] = device
	}

	if len(seen) == 0 && resolverErr != nil {
		return nil, resolverErr
	}
	return devicesFromMap(seen), nil
}

func deviceFromEntry(entry *zeroconf.ServiceEntry) (Device, bool) {
	if entry.Port == 0 {
		return Device{}, false
	}

	ip := pickIPv4(entry.AddrIPv4)
	if ip == nil {
		return Device{}, false
	}

	host := ip.String()
	id := net.JoinHostPort(host, strconv.Itoa(entry.Port))

	typ := strings.TrimSuffix(entry.Service, ".")
	typ = strings.TrimPrefix(typ, "_")
	typ = strings.TrimSuffix(typ, "._tcp")

	name := strings.TrimSpace(entry.Instance)
	if name == "" {
		name = strings.TrimSuffix(strings.TrimSpace(entry.HostName), ".")
	}

	return Device{
		ID:      id,
		Host:    host,
		Port:    entry.Port,
		Name:    name,
		Type:    typ,
		Version: parseTXT(entry.Text)["version"],
	}, true
}

func pickIPv4(ips []net.IP) net.IP {
	for _, ip := range ips {
		if ip == nil {
			continue
		}
		if v4 := ip.To4(); v4 != nil {
			return v4
		}
	}
	return nil
}

func parseTXT(records []string) map[string]string {
	out := map[string]string{}
	for _, record := range records {
		record = strings.TrimSpace(record)
		if record == "" {
			continue
		}
		key, value, ok := strings.Cut(record, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if key == "" {
			continue
		}
		out[key] = value
	}
	return out
}
