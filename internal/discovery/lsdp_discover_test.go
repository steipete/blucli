package discovery

import (
	"context"
	"net"
	"testing"
	"time"
)

func TestDiscoverLSDP_ReceivesAnnounce(t *testing.T) {
	// No t.Parallel: uses UDP port binding.

	tmp, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero, Port: 0})
	if err != nil {
		t.Fatalf("listen udp: %v", err)
	}
	port := tmp.LocalAddr().(*net.UDPAddr).Port
	_ = tmp.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 350*time.Millisecond)
	defer cancel()
	ctx = WithLSDPPortOverride(ctx, port)

	go func() {
		time.Sleep(25 * time.Millisecond)
		conn, err := net.DialUDP("udp4", nil, &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: port})
		if err != nil {
			return
		}
		defer conn.Close()

		packet := announcePacket(net.IPv4(127, 0, 0, 1))
		_, _ = conn.Write(packet)
	}()

	devs, err := discoverLSDP(ctx)
	if err != nil {
		t.Fatalf("discoverLSDP err = %v", err)
	}
	if len(devs) == 0 {
		t.Fatalf("no devices")
	}
	found := false
	for _, d := range devs {
		if d.ID == "127.0.0.1:11000" && d.Type == "musc" && d.Version == "4.2.1" && d.Source == "lsdp" {
			found = true
		}
	}
	if !found {
		t.Fatalf("devs=%+v", devs)
	}
}
