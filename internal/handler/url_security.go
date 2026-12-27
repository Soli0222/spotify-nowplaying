package handler

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

var (
	errInvalidPublicHTTPSURL = errors.New("URL must be https and resolve to a public address")
	errMisskeyRedirect       = errors.New("misskey API redirects are not allowed")

	misskeyTransport = newMisskeyTransport(publicHTTPSDialer{
		lookupIP: net.DefaultResolver.LookupNetIP,
		dial:     (&net.Dialer{KeepAlive: 30 * time.Second}).DialContext,
	})
	misskeyAuthClient = newMisskeyHTTPClient(10*time.Second, misskeyTransport)
	misskeyPostClient = newMisskeyHTTPClient(30*time.Second, misskeyTransport)
)

func newMisskeyHTTPClient(timeout time.Duration, transport http.RoundTripper) *http.Client {
	return &http.Client{
		Transport: transport,
		Timeout:   timeout,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return errMisskeyRedirect
		},
	}
}

type misskeyHTTPSTransport struct {
	*http.Transport
}

func newMisskeyTransport(d publicHTTPSDialer) *misskeyHTTPSTransport {
	return &misskeyHTTPSTransport{&http.Transport{
		// Do not use environment proxies: the dialer must check the actual destination.
		DialContext:         d.DialContext,
		ForceAttemptHTTP2:   true,
		MaxIdleConns:        100,
		IdleConnTimeout:     90 * time.Second,
		TLSHandshakeTimeout: 10 * time.Second,
	}}
}

func (t *misskeyHTTPSTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if !isHTTPSDestination(req.URL) {
		return nil, errInvalidPublicHTTPSURL
	}
	return t.Transport.RoundTrip(req)
}

func isHTTPSDestination(u *url.URL) bool {
	host := u.Hostname()
	return u.Scheme == "https" && u.Opaque == "" && u.User == nil && host != "" && !strings.Contains(host, "%")
}

func parseMisskeyInstanceURL(rawURL string) (*url.URL, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	if !isHTTPSDestination(parsed) {
		return nil, errInvalidPublicHTTPSURL
	}
	if ip, err := netip.ParseAddr(parsed.Hostname()); err == nil && !isPublicIP(ip) {
		return nil, errInvalidPublicHTTPSURL
	}

	parsed.Path, parsed.RawPath = "", ""
	parsed.RawQuery, parsed.ForceQuery = "", false
	parsed.Fragment, parsed.RawFragment = "", ""
	return parsed, nil
}

func normalizeMisskeyInstanceURL(rawURL string) (string, error) {
	parsed, err := parseMisskeyInstanceURL(rawURL)
	if err != nil {
		return "", err
	}
	return parsed.String(), nil
}

func validatePublicHTTPSURL(ctx context.Context, rawURL string) (string, error) {
	parsed, err := parseMisskeyInstanceURL(rawURL)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if _, err := resolvePublicAddresses(ctx, parsed.Hostname(), net.DefaultResolver.LookupNetIP); err != nil {
		return "", err
	}
	return parsed.String(), nil
}

type lookupIPFunc func(context.Context, string, string) ([]netip.Addr, error)

func resolvePublicAddresses(ctx context.Context, host string, lookupIP lookupIPFunc) ([]netip.Addr, error) {
	ip, err := netip.ParseAddr(host)
	if err == nil {
		if !isPublicIP(ip) {
			return nil, errInvalidPublicHTTPSURL
		}
		return []netip.Addr{ip.Unmap()}, nil
	}

	ips, err := lookupIP(ctx, "ip", host)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to resolve host: %w", errInvalidPublicHTTPSURL, err)
	}
	if len(ips) == 0 {
		return nil, errInvalidPublicHTTPSURL
	}
	for _, ip := range ips {
		if !isPublicIP(ip) {
			return nil, errInvalidPublicHTTPSURL
		}
	}
	return ips, nil
}

type publicHTTPSDialer struct {
	lookupIP lookupIPFunc
	dial     func(context.Context, string, string) (net.Conn, error)
}

func (d publicHTTPSDialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	ips, err := resolvePublicAddresses(ctx, host, d.lookupIP)
	if err != nil {
		return nil, err
	}

	// Pin the connection to a checked IP. HTTPS still verifies the original hostname.
	var dialErr error
	for _, ip := range ips {
		conn, err := d.dial(ctx, network, net.JoinHostPort(ip.Unmap().String(), port))
		if err == nil {
			return conn, nil
		}
		if dialErr == nil {
			dialErr = err
		}
	}
	return nil, dialErr
}

var globalUnicastIPv6 = netip.MustParsePrefix("2000::/3")

// IsGlobalUnicast permits some IANA special-purpose ranges that are not valid instances.
var reservedInstancePrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.31.196.0/24"),
	netip.MustParsePrefix("192.52.193.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"),
	netip.MustParsePrefix("192.175.48.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("2001::/23"),
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"),
	netip.MustParsePrefix("2620:4f:8000::/48"),
	netip.MustParsePrefix("3fff::/20"),
}

func isPublicIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	if ip.Zone() != "" || !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return false
	}
	if ip.Is6() && !globalUnicastIPv6.Contains(ip) {
		return false
	}
	for _, prefix := range reservedInstancePrefixes {
		if prefix.Contains(ip) {
			return false
		}
	}
	return true
}
