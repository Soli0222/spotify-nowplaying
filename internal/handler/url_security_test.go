package handler

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidatePublicHTTPSURL_PublicIP(t *testing.T) {
	result, err := validatePublicHTTPSURL(t.Context(), "https://8.8.8.8/custom%2Fpath?query=true#fragment")

	require.NoError(t, err)
	assert.Equal(t, "https://8.8.8.8", result)
}

func TestValidatePublicHTTPSURL_RejectsUnsafeURLs(t *testing.T) {
	tests := []string{
		"http://8.8.8.8",
		"https://127.0.0.1",
		"https://10.0.0.1",
		"https://172.16.0.1",
		"https://192.168.0.1",
		"https://169.254.169.254",
		"https://100.64.0.1",
		"https://[::ffff:192.168.0.1]",
		"https://[fe80::1%25eth0]",
		"https://user@example.com",
	}

	for _, rawURL := range tests {
		t.Run(rawURL, func(t *testing.T) {
			_, err := validatePublicHTTPSURL(t.Context(), rawURL)
			assert.Error(t, err)
		})
	}
}

func TestPublicInstanceIPs(t *testing.T) {
	public := []string{"8.8.8.8", "2001:4860:4860::8888", "::ffff:8.8.8.8"}
	for _, ip := range public {
		assert.True(t, isPublicIP(netip.MustParseAddr(ip)), ip)
	}
	blocked := []string{
		"0.0.0.1", "10.0.0.1", "100.64.0.1", "127.0.0.1", "169.254.169.254",
		"172.16.0.1", "192.0.0.1", "192.0.2.1", "192.168.0.1", "198.18.0.1",
		"198.51.100.1", "203.0.113.1", "224.0.0.1", "240.0.0.1", "255.255.255.255",
		"::", "::1", "::ffff:100.64.0.1", "::ffff:169.254.169.254", "::ffff:192.0.2.1",
		"64:ff9b::a00:1", "100::1", "2001::1", "2001:db8::1", "2002::1",
		"3fff::1", "fc00::1", "fe80::1", "fec0::1", "ff00::1",
	}
	for _, ip := range blocked {
		assert.False(t, isPublicIP(netip.MustParseAddr(ip)), ip)
	}
}

func TestMisskeyClientRejectsUnsafeDestinationsBeforeDial(t *testing.T) {
	for _, tc := range []struct {
		url string
		ips []netip.Addr
	}{
		{url: "http://8.8.8.8/api/i"},
		{url: "https://127.0.0.1/api/i"},
		{url: "https://[::ffff:127.0.0.1]/api/i"},
		{url: "https://misskey.example/api/i", ips: []netip.Addr{netip.MustParseAddr("10.0.0.1")}},
		{url: "https://mixed.example/api/i", ips: []netip.Addr{netip.MustParseAddr("8.8.8.8"), netip.MustParseAddr("fc00::1")}},
		{url: "https://empty.example/api/i"},
	} {
		t.Run(tc.url, func(t *testing.T) {
			var dialCalls atomic.Int32
			dialer := publicHTTPSDialer{
				lookupIP: func(context.Context, string, string) ([]netip.Addr, error) {
					return tc.ips, nil
				},
				dial: func(context.Context, string, string) (net.Conn, error) {
					dialCalls.Add(1)
					return nil, errors.New("dial should not have run")
				},
			}
			client := newMisskeyHTTPClient(time.Second, newMisskeyTransport(dialer))
			req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, tc.url, strings.NewReader("{}"))
			require.NoError(t, err)
			resp, err := client.Do(req)
			require.ErrorIs(t, err, errInvalidPublicHTTPSURL)
			assert.Nil(t, resp)
			assert.Zero(t, dialCalls.Load())
		})
	}
}

func TestMisskeyDialerPinsResolvedAddresses(t *testing.T) {
	var lookups int
	var dialed []string
	conn, peer := net.Pipe()
	t.Cleanup(func() { _ = peer.Close() })
	dialer := publicHTTPSDialer{
		lookupIP: func(_ context.Context, network, host string) ([]netip.Addr, error) {
			lookups++
			assert.Equal(t, "ip", network)
			assert.Equal(t, "misskey.example", host)
			return []netip.Addr{netip.MustParseAddr("2001:4860:4860::8888"), netip.MustParseAddr("::ffff:8.8.8.8")}, nil
		},
		dial: func(_ context.Context, network, address string) (net.Conn, error) {
			assert.Equal(t, "tcp", network)
			dialed = append(dialed, address)
			if len(dialed) == 1 {
				return nil, errors.New("first address unavailable")
			}
			return conn, nil
		},
	}

	result, err := dialer.DialContext(t.Context(), "tcp", "misskey.example:8443")
	require.NoError(t, err)
	require.Same(t, conn, result)
	require.NoError(t, result.Close())
	assert.Equal(t, 1, lookups)
	assert.Equal(t, []string{"[2001:4860:4860::8888]:8443", "8.8.8.8:8443"}, dialed)
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestMisskeyClientDoesNotFollowRedirects(t *testing.T) {
	for _, location := range []string{"https://10.0.0.1/api/i", "https://[::ffff:127.0.0.1]/api/i", "/different/path"} {
		t.Run(location, func(t *testing.T) {
			var requested []string
			client := newMisskeyHTTPClient(time.Second, roundTripFunc(func(req *http.Request) (*http.Response, error) {
				requested = append(requested, req.URL.String())
				require.NotNil(t, req.Body)
				defer func() { _ = req.Body.Close() }()
				if len(requested) > 1 {
					return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
				}
				return &http.Response{
					StatusCode: http.StatusTemporaryRedirect,
					Header:     http.Header{"Location": {location}},
					Body:       io.NopCloser(strings.NewReader("redirect")),
				}, nil
			}))
			original := "https://misskey.example/api/i"
			req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, original, strings.NewReader(`{"i":"test-token"}`))
			require.NoError(t, err)
			_, err = client.Do(req)
			require.ErrorIs(t, err, errMisskeyRedirect)
			assert.Equal(t, []string{original}, requested)
		})
	}
}
