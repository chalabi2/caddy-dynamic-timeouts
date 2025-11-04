//go:build integration
// +build integration

package requestdeadline

import (
	"fmt"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/caddyserver/caddy/v2/caddytest"
)

// startUpstream starts a simple HTTP server that sleeps by the duration in the path (e.g., /sleep/300ms) then responds 200 OK.
func startUpstream(t *testing.T) (addr string, closeFn func()) {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/sleep/", func(w http.ResponseWriter, r *http.Request) {
		var d time.Duration
		if _, err := fmt.Sscanf(r.URL.Path, "/sleep/%s", &d); err == nil {
			_ = d
		}
		if parts := len(r.URL.Path); parts > 7 {
			// fallback parse
			s := r.URL.Path[len("/sleep/"):]
			if dd, err := time.ParseDuration(s); err == nil {
				d = dd
			}
		}
		time.Sleep(d)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Handler: mux}
	go server.Serve(ln)
	return ln.Addr().String(), func() {
		_ = server.Close()
		_ = ln.Close()
	}
}

func TestIntegration_DefaultTimeoutCauses504(t *testing.T) {
	addr, stop := startUpstream(t)
	defer stop()

	tester := caddytest.NewTester(t)

	config := fmt.Sprintf(`
{
    admin localhost:2999
    auto_https off
}

http://127.0.0.1:28081 {
    route {
        request_deadline {
            default 200ms
            add_headers
        }
        reverse_proxy %s
    }
}
`, addr)

	tester.InitServer(config, "caddyfile")

	resp, err := http.Get("http://127.0.0.1:28081/sleep/500ms")
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 504 {
		t.Fatalf("expected 504, got %d", resp.StatusCode)
	}
}

func TestIntegration_TierAllowsSuccess(t *testing.T) {
	addr, stop := startUpstream(t)
	defer stop()

	tester := caddytest.NewTester(t)

	config := fmt.Sprintf(`
{
    admin localhost:2999
    auto_https off
}

http://127.0.0.1:28082 {
    route {
        request_deadline {
            from header X-User-Tier
            default 200ms
            tiers {
                PREMIUM 1s
            }
            add_headers
        }
        reverse_proxy %s
    }
}
`, addr)

	tester.InitServer(config, "caddyfile")

	req, _ := http.NewRequest("GET", "http://127.0.0.1:28082/sleep/300ms", nil)
	req.Header.Set("X-User-Tier", "PREMIUM")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}
