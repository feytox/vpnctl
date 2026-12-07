package state

import "testing"

func TestNewAndUpgrade(t *testing.T) {
	s := New(8443)
	if s.HyPort != 443 || s.XrayPort != 443 || s.VisionPort != DefaultVisionPort || s.GRPCPort != DefaultGRPCPort || s.SubPort != 8443 {
		t.Fatalf("unexpected ports: %+v", s)
	}
	if s.GRPCService == "" || s.XHTTPPath == "" {
		t.Fatalf("expected non-empty service and path")
	}

	legacy := &State{
		HyPort:   443,
		XrayPort: 443,
		SubPort:  8443,
		Relays:   []*Relay{{Name: "nl", Host: "5.6.7.8", HyPort: 443, GRPCPort: 2053, LocalHop: "30000-39999", LocalGRPC: 2054}},
	}
	newPorts := legacy.Upgrade()
	if len(newPorts) != 2 || legacy.GRPCPort != DefaultGRPCPort || legacy.VisionPort != DefaultVisionPort {
		t.Fatalf("unexpected upgrade result: ports=%v state=%+v", newPorts, legacy)
	}
	if legacy.Relays[0].VisionPort != DefaultVisionPort {
		t.Fatalf("expected relay VisionPort=%d, got %d", DefaultVisionPort, legacy.Relays[0].VisionPort)
	}
}
