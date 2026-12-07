package render

import (
	"fmt"
	"net"
	"net/url"
	"strconv"

	"vpnctl/internal/state"
)

// Links are parsed by Hiddify's ray2sing: it understands the "443,30000-39999"
// port list and normalises "obfs-password" to "obfspassword".

func HyLink(s *state.State, c *state.Client) string {
	ports := strconv.Itoa(s.HyPort)
	if s.HopRange != "" {
		ports += "," + s.HopRange
	}
	return hyLink(s, c, ports, "hy2")
}

func hyLink(s *state.State, c *state.Client, ports, label string) string {
	q := url.Values{}
	q.Set("obfs", "salamander")
	q.Set("obfs-password", s.HyObfs)
	q.Set("sni", s.SNI)
	q.Set("insecure", "1") // self-signed; salamander already authenticates the server
	if s.HopRange != "" {
		q.Set("hop_interval", "30s")
	}
	return fmt.Sprintf("hysteria2://%s:%s@%s:%s/?%s#%s", c.Name, c.HyPass, s.Host, ports,
		q.Encode(), url.PathEscape(s.Name+" "+label))
}

func vless(s *state.State, uuid, sid string, port int, label string, transport url.Values) string {
	q := url.Values{}
	q.Set("encryption", "none")
	q.Set("security", "reality")
	q.Set("sni", s.SNI)
	q.Set("fp", "chrome")
	q.Set("pbk", s.RealityPub)
	q.Set("sid", sid)
	for k, v := range transport {
		q[k] = v
	}
	return fmt.Sprintf("vless://%s@%s?%s#%s", uuid, net.JoinHostPort(s.Host, strconv.Itoa(port)),
		q.Encode(), url.PathEscape(s.Name+" "+label))
}

func VisionLink(s *state.State, c *state.Client) string {
	return vless(s, c.UUID, c.ShortID, s.VisionPort, "vision", url.Values{"type": {"tcp"}, "flow": {"xtls-rprx-vision"}})
}

func XHTTPLink(s *state.State, c *state.Client) string {
	return vless(s, c.UUID, c.ShortID, s.XrayPort, "xhttp", url.Values{"type": {"xhttp"}, "path": {s.XHTTPPath}, "mode": {"auto"}})
}

func GRPCLink(s *state.State, c *state.Client) string {
	return grpcLink(s, c.UUID, c.ShortID, "grpc")
}

func grpcLink(s *state.State, uuid, sid, label string) string {
	return vless(s, uuid, sid, s.GRPCPort, label, url.Values{"type": {"grpc"}, "serviceName": {s.GRPCService}, "mode": {"gun"}})
}

// Links go into the subscription. XHTTP is left out: upstream sing-box does not
// support it, and Hiddify's fork could not reach the pinned Xray 26.6.27.
func Links(s *state.State, c *state.Client) []string {
	return []string{VisionLink(s, c), HyLink(s, c), GRPCLink(s, c)}
}

func SubURL(s *state.State, c *state.Client) string {
	return fmt.Sprintf("https://%s/%s#%s", net.JoinHostPort(s.Host, strconv.Itoa(s.SubPort)), c.SubToken,
		url.PathEscape(s.Name))
}
