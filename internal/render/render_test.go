package render

import (
	"encoding/json"
	"net/url"
	"strings"
	"testing"

	"vpnctl/internal/state"
)

func testState() (*state.State, *state.Client) {
	s := state.New(8443)
	s.Name = "nl"
	s.Host = "1.2.3.4"
	s.SNI = "example.com"
	s.HopRange = "20000-29999"
	c := state.NewClient("phone")
	s.Clients = append(s.Clients, c)
	return s, c
}

func TestHysteriaConfig(t *testing.T) {
	s, c := testState()
	cfg := HysteriaConfig(s)
	for _, want := range []string{
		"maxIdleTimeout: 120s",
		"ignoreClientBandwidth: true",
		"type: salamander",
		c.HyPass,
	} {
		if !strings.Contains(cfg, want) {
			t.Fatalf("HysteriaConfig missing %q:\n%s", want, cfg)
		}
	}
}

func TestXrayConfig(t *testing.T) {
	s, c := testState()
	raw, err := XrayConfig(s)
	if err != nil {
		t.Fatalf("XrayConfig error: %v", err)
	}
	var cfg struct {
		Inbounds []struct {
			Tag      string `json:"tag"`
			Port     int    `json:"port"`
			Settings struct {
				Clients []struct {
					ID   string `json:"id"`
					Flow string `json:"flow"`
				} `json:"clients"`
			} `json:"settings"`
			StreamSettings struct {
				Network string `json:"network"`
				Sockopt struct {
					TCPKeepAliveIdle     int  `json:"tcpKeepAliveIdle"`
					TCPKeepAliveInterval int  `json:"tcpKeepAliveInterval"`
					TCPNoDelay           bool `json:"tcpNoDelay"`
				} `json:"sockopt"`
			} `json:"streamSettings"`
		} `json:"inbounds"`
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if len(cfg.Inbounds) != 3 {
		t.Fatalf("expected 3 inbounds, got %d", len(cfg.Inbounds))
	}
	byTag := map[string]int{}
	for i, in := range cfg.Inbounds {
		byTag[in.Tag] = i
		if in.StreamSettings.Sockopt.TCPKeepAliveIdle != 30 || !in.StreamSettings.Sockopt.TCPNoDelay {
			t.Fatalf("unexpected sockopt in %s: %+v", in.Tag, in.StreamSettings.Sockopt)
		}
		if len(in.Settings.Clients) != 1 || in.Settings.Clients[0].ID != c.UUID {
			t.Fatalf("unexpected clients in %s: %+v", in.Tag, in.Settings.Clients)
		}
	}
	vi := cfg.Inbounds[byTag["vision-in"]]
	if vi.Port != s.VisionPort || vi.StreamSettings.Network != "raw" || vi.Settings.Clients[0].Flow != "xtls-rprx-vision" {
		t.Fatalf("unexpected vision-in: %+v", vi)
	}
	for _, tag := range []string{"xhttp-in", "grpc-in"} {
		in := cfg.Inbounds[byTag[tag]]
		if in.Settings.Clients[0].Flow != "" {
			t.Fatalf("expected empty flow in %s, got %q", tag, in.Settings.Clients[0].Flow)
		}
	}
}

func TestLinks(t *testing.T) {
	s, c := testState()
	links := Links(s, c)
	if len(links) != 3 {
		t.Fatalf("expected 3 links, got %d", len(links))
	}
	u0, err := url.Parse(links[0])
	if err != nil || u0.Scheme != "vless" || u0.Query().Get("flow") != "xtls-rprx-vision" || u0.Query().Get("type") != "tcp" {
		t.Fatalf("unexpected vision link: %q (err=%v)", links[0], err)
	}
	_, hyRest, ok := strings.Cut(links[1], "?")
	hyQuery, _, _ := strings.Cut(hyRest, "#")
	hyVals, err := url.ParseQuery(hyQuery)
	if !ok || !strings.HasPrefix(links[1], "hysteria2://") || err != nil || hyVals.Get("hop_interval") != "30s" {
		t.Fatalf("unexpected hy2 link: %q (err=%v)", links[1], err)
	}
	u2, err := url.Parse(links[2])
	if err != nil || u2.Scheme != "vless" || u2.Query().Get("type") != "grpc" {
		t.Fatalf("unexpected grpc link: %q (err=%v)", links[2], err)
	}
}
