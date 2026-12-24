package netguard

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

var (
	// ErrBlockedIP indicates an outbound target resolved to a disallowed private or special-use address.
	ErrBlockedIP = errors.New("destination IP is blocked by SSRF guard")
	// ErrInvalidScheme indicates a non-http(s) URL scheme.
	ErrInvalidScheme = errors.New("only http and https URLs are allowed")
)

var blockedPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("10.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("127.0.0.0/8"),
	netip.MustParsePrefix("169.254.0.0/16"),
	netip.MustParsePrefix("172.16.0.0/12"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.168.0.0/16"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("224.0.0.0/4"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("::/128"),
	netip.MustParsePrefix("::1/128"),
	netip.MustParsePrefix("fc00::/7"),
	netip.MustParsePrefix("fe80::/10"),
	netip.MustParsePrefix("ff00::/8"),
}

// ValidateURL parses and normalizes an http/https target URL.
func ValidateURL(raw string, allowPrivate bool) (*url.URL, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, errors.New("URL cannot be empty")
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return nil, fmt.Errorf("%w: %q", ErrInvalidScheme, u.Scheme)
	}
	if u.Hostname() == "" {
		return nil, errors.New("URL must include a hostname")
	}
	u.Fragment = ""

	if !allowPrivate {
		host := strings.ToLower(u.Hostname())
		if host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") {
			return nil, fmt.Errorf("%w: host %q", ErrBlockedIP, host)
		}
		if addr, err := netip.ParseAddr(host); err == nil {
			if IsDisallowedAddr(addr) {
				return nil, fmt.Errorf("%w: %s", ErrBlockedIP, addr.String())
			}
		}
	}
	return u, nil
}

// IsDisallowedAddr returns true for private, loopback, link-local, multicast, and metadata IP ranges.
func IsDisallowedAddr(addr netip.Addr) bool {
	addr = addr.Unmap()
	if addr.IsLoopback() || addr.IsPrivate() || addr.IsLinkLocalUnicast() || addr.IsLinkLocalMulticast() || addr.IsMulticast() || addr.IsUnspecified() {
		return true
	}
	for _, prefix := range blockedPrefixes {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}

// NewDialContext returns a DialContext function that blocks DNS rebinding / SSRF targets unless allowPrivate is true.
func NewDialContext(timeout time.Duration, allowPrivate bool) func(ctx context.Context, network, addr string) (net.Conn, error) {
	dialer := &net.Dialer{
		Timeout:   timeout,
		KeepAlive: 30 * time.Second,
	}
	resolver := net.DefaultResolver

	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, err
		}
		if allowPrivate {
			return dialer.DialContext(ctx, network, addr)
		}

		// Direct IP literal
		if parsed, err := netip.ParseAddr(host); err == nil {
			if IsDisallowedAddr(parsed) {
				return nil, fmt.Errorf("%w: %s", ErrBlockedIP, parsed.String())
			}
			return dialer.DialContext(ctx, network, net.JoinHostPort(parsed.String(), port))
		}

		ips, err := resolver.LookupNetIP(ctx, "ip", host)
		if err != nil {
			return nil, err
		}
		if len(ips) == 0 {
			return nil, fmt.Errorf("DNS lookup returned no addresses for %q", host)
		}
		for _, ip := range ips {
			if IsDisallowedAddr(ip) {
				return nil, fmt.Errorf("%w: %s resolved to %s", ErrBlockedIP, host, ip.String())
			}
		}
		// Dial the validated literal IP to defeat DNS rebinding between check and connect.
		return dialer.DialContext(ctx, network, net.JoinHostPort(ips[0].String(), port))
	}
}
