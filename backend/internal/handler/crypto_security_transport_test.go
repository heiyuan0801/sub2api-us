package handler

import (
	"crypto/tls"
	"net/http"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
)

func TestCryptoSecureTransport(t *testing.T) {
	newReq := func(remoteAddr, host string, tlsState *tls.ConnectionState, headers map[string][]string) *http.Request {
		req, err := http.NewRequest(http.MethodGet, "http://"+host+"/api/v1/admin/crypto/config", nil)
		if err != nil {
			t.Fatalf("new request: %v", err)
		}
		req.RemoteAddr = remoteAddr
		req.Host = host
		req.TLS = tlsState
		for k, vals := range headers {
			for _, v := range vals {
				req.Header.Add(k, v)
			}
		}
		return req
	}

	tests := []struct {
		name string
		req  *http.Request
		cfg  *config.Config
		want bool
	}{
		{
			name: "direct TLS always allowed",
			req:  newReq("93.184.216.34:443", "openmo.dev", &tls.ConnectionState{}, nil),
			cfg:  &config.Config{},
			want: true,
		},
		{
			name: "private Docker reverse proxy with single X-Forwarded-Proto https allowed when trusted_proxies unset",
			req: newReq("172.18.0.2:54321", "openmo.dev", nil, map[string][]string{
				"X-Forwarded-Proto": {"https"},
			}),
			cfg:  &config.Config{},
			want: true,
		},
		{
			name: "loopback Nginx reverse proxy with single X-Forwarded-Proto https allowed when trusted_proxies wildcard-only",
			req: newReq("127.0.0.1:54321", "openmo.dev", nil, map[string][]string{
				"X-Forwarded-Proto": {"HTTPS"},
			}),
			cfg: &config.Config{
				Server: config.ServerConfig{
					TrustedProxies:           []string{"0.0.0.0/0"},
					TrustedProxiesConfigured: true,
				},
			},
			want: true,
		},
		{
			name: "public peer cannot spoof X-Forwarded-Proto https",
			req: newReq("93.184.216.34:54321", "openmo.dev", nil, map[string][]string{
				"X-Forwarded-Proto": {"https"},
			}),
			cfg:  &config.Config{},
			want: false,
		},
		{
			name: "conflicting multiple X-Forwarded-Proto headers rejected even from private peer",
			req: newReq("172.18.0.2:54321", "openmo.dev", nil, map[string][]string{
				"X-Forwarded-Proto": {"https", "http"},
			}),
			cfg:  &config.Config{},
			want: false,
		},
		{
			name: "explicit trusted_proxies strictly rejects non-listed private peer",
			req: newReq("10.0.0.99:54321", "openmo.dev", nil, map[string][]string{
				"X-Forwarded-Proto": {"https"},
			}),
			cfg: &config.Config{
				Server: config.ServerConfig{
					TrustedProxies:           []string{"10.0.0.5"},
					TrustedProxiesConfigured: true,
				},
			},
			want: false,
		},
		{
			name: "explicit trusted_proxies allows listed proxy",
			req: newReq("10.0.0.5:54321", "openmo.dev", nil, map[string][]string{
				"X-Forwarded-Proto": {"https"},
			}),
			cfg: &config.Config{
				Server: config.ServerConfig{
					TrustedProxies:           []string{"10.0.0.5"},
					TrustedProxiesConfigured: true,
				},
			},
			want: true,
		},
		{
			name: "direct localhost SSH tunnel without forwarded headers allowed",
			req:  newReq("127.0.0.1:54321", "localhost:8080", nil, nil),
			cfg:  &config.Config{},
			want: true,
		},
		{
			name: "loopback with http X-Forwarded-Proto rejected",
			req: newReq("127.0.0.1:54321", "localhost:8080", nil, map[string][]string{
				"X-Forwarded-Proto": {"http"},
			}),
			cfg:  &config.Config{},
			want: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := cryptoSecureTransport(tc.req, tc.cfg); got != tc.want {
				t.Fatalf("cryptoSecureTransport() = %v, want %v", got, tc.want)
			}
		})
	}
}
