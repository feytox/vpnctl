package sub

import (
	"strings"
	"testing"

	"vpnctl/internal/state"
)

func TestRelayLink(t *testing.T) {
	s := &state.State{Name: "ru1", Host: "9.9.9.9"}
	rl := &state.Relay{
		Name:        "nl",
		Host:        "1.2.3.4",
		HyPort:      443,
		VisionPort:  2052,
		GRPCPort:    2053,
		LocalHop:    "30000-39999",
		LocalVision: 2055,
		LocalGRPC:   2054,
	}

	hy := relayLink("hysteria2://u:p@1.2.3.4:443,20000-29999/?obfs=salamander#nl%20hy2", s, rl)
	if !strings.Contains(hy, "@9.9.9.9:30000-39999/") || !strings.HasSuffix(hy, "#nl%20hy2%20via%20ru1") {
		t.Fatalf("unexpected hy relay link: %q", hy)
	}

	vis := relayLink("vless://id@1.2.3.4:2052?type=tcp&flow=xtls-rprx-vision#nl%20vision", s, rl)
	if !strings.Contains(vis, "@9.9.9.9:2055?") || !strings.HasSuffix(vis, "#nl%20vision%20via%20ru1") {
		t.Fatalf("unexpected vision relay link: %q", vis)
	}

	grpc := relayLink("vless://id@1.2.3.4:2053?type=grpc#nl%20grpc", s, rl)
	if !strings.Contains(grpc, "@9.9.9.9:2054?") || !strings.HasSuffix(grpc, "#nl%20grpc%20via%20ru1") {
		t.Fatalf("unexpected grpc relay link: %q", grpc)
	}

	rl.LocalVision = 0
	if got := relayLink("vless://id@1.2.3.4:2052?type=tcp&flow=xtls-rprx-vision#nl%20vision", s, rl); got != "" {
		t.Fatalf("expected empty link when LocalVision=0, got %q", got)
	}
}
