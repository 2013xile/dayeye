package server

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"strings"
)

type clientIPKey struct{}

// ClientIP returns the address resolved by NewRouter, or the direct peer
// when the request has not passed through the router.
func ClientIP(r *http.Request) string {
	if ip, ok := r.Context().Value(clientIPKey{}).(string); ok {
		return ip
	}
	return peerIP(r.RemoteAddr)
}

func peerIP(remote string) string {
	if host, _, err := net.SplitHostPort(remote); err == nil {
		remote = host
	}
	if ip, err := netip.ParseAddr(remote); err == nil {
		return ip.Unmap().String()
	}
	return remote
}

type proxies []netip.Prefix

func parseProxies(entries []string) (proxies, error) {
	var trusted proxies
	for i, entry := range entries {
		entry = strings.TrimSpace(entry)
		prefix, err := netip.ParsePrefix(entry)
		if err != nil {
			ip, err := netip.ParseAddr(entry)
			if err != nil || ip.Zone() != "" {
				return nil, fmt.Errorf("trusted_proxies[%d]: expected an IP address or CIDR", i)
			}
			ip = ip.Unmap()
			prefix = netip.PrefixFrom(ip, ip.BitLen())
		}
		trusted = append(trusted, prefix)
	}
	return trusted, nil
}

// TrustedProxyList normalizes a comma-separated setting or a configuration
// file array. Validate here as well so startup fails before opening listeners.
func TrustedProxyList(value any) ([]string, error) {
	var entries []string
	switch v := value.(type) {
	case string:
		if strings.TrimSpace(v) != "" {
			entries = strings.Split(v, ",")
		}
	case []string:
		entries = v
	case []any:
		for _, item := range v {
			s, ok := item.(string)
			if !ok {
				return nil, fmt.Errorf("trusted_proxies: expected a list of strings")
			}
			entries = append(entries, s)
		}
	default:
		return nil, fmt.Errorf("trusted_proxies: expected IP addresses or CIDRs")
	}
	prefixes, err := parseProxies(entries)
	if err != nil {
		return nil, err
	}
	result := make([]string, len(prefixes))
	for i, p := range prefixes {
		result[i] = p.String()
	}
	return result, nil
}

func (p proxies) contains(ip netip.Addr) bool {
	for _, prefix := range p {
		if prefix.Contains(ip) {
			return true
		}
	}
	return false
}

func (p proxies) resolve(r *http.Request) string {
	peer := peerIP(r.RemoteAddr)
	addr, err := netip.ParseAddr(peer)
	if err != nil || !p.contains(addr) {
		return peer
	}
	values := r.Header.Values("X-Forwarded-For")
	for i := len(values) - 1; i >= 0; i-- {
		parts := strings.Split(values[i], ",")
		for j := len(parts) - 1; j >= 0; j-- {
			ip, err := netip.ParseAddr(strings.TrimSpace(parts[j]))
			if err == nil && ip.Zone() == "" && !p.contains(ip.Unmap()) {
				return ip.Unmap().String()
			}
		}
	}
	if ip, err := netip.ParseAddr(strings.TrimSpace(r.Header.Get("X-Real-IP"))); err == nil && ip.Zone() == "" {
		return ip.Unmap().String()
	}
	return peer
}

func (p proxies) middleware(hsts bool, limit int64) func(http.Handler) http.Handler {
	if limit == 0 {
		limit = 1 << 20
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := w.Header()
			h.Set("X-Content-Type-Options", "nosniff")
			if h.Get("X-Frame-Options") == "" {
				h.Set("X-Frame-Options", "DENY")
			}
			if h.Get("Referrer-Policy") == "" {
				h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
			}
			if hsts {
				h.Set("Strict-Transport-Security", "max-age=31536000")
			}
			if limit > 0 && r.Body != nil && r.Body != http.NoBody {
				r.Body = http.MaxBytesReader(w, r.Body, limit)
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), clientIPKey{}, p.resolve(r))))
		})
	}
}
