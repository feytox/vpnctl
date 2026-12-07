package sys

import (
	"strings"
	"testing"

	"vpnctl/internal/state"
)

func TestNftRulesRelayVision(t *testing.T) {
	s := &state.State{
		HyPort:   443,
		HopRange: "20000-29999",
		Relays: []*state.Relay{
			{Name: "nl", Host: "1.2.3.4", HyPort: 443, VisionPort: 2052, GRPCPort: 2053, LocalHop: "30000-39999", LocalVision: 2055, LocalGRPC: 2054},
			{Name: "old", Host: "5.6.7.8", HyPort: 443, VisionPort: 2052, GRPCPort: 2053, LocalHop: "40000-49999", LocalVision: 0, LocalGRPC: 2056},
		},
	}
	rules := NftRules(s)
	if !strings.Contains(rules, "tcp dport 2055 dnat ip to 1.2.3.4:2052") {
		t.Fatalf("missing vision DNAT rule:\n%s", rules)
	}
	if strings.Contains(rules, "tcp dport 0") {
		t.Fatalf("unexpected dport 0 in rules:\n%s", rules)
	}
}
