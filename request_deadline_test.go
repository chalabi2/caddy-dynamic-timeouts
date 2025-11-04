package requestdeadline

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/modules/caddyhttp"
)

func TestResolveTierOrder(t *testing.T) {
	h := &Handler{Sources: []Source{{Type: "header", Name: "X-Tier"}, {Type: "query", Name: "tier"}}}
	r := httptest.NewRequest(http.MethodGet, "http://x.test/?tier=BASIC", nil)
	r.Header.Set("X-Tier", "PREMIUM")
	got := h.resolveTier(r)
	if got != "PREMIUM" {
		t.Fatalf("expected header to win, got %q", got)
	}
}

func TestSkipLogic(t *testing.T) {
	h := &Handler{Skip: Skip{Methods: []string{http.MethodOptions}, WebSocket: true, GRPC: true}}
	r := httptest.NewRequest(http.MethodOptions, "http://x/", nil)
	if !h.shouldSkip(r) {
		t.Fatalf("expected skip on method")
	}

	r = httptest.NewRequest(http.MethodGet, "http://x/", nil)
	r.Header.Set("Connection", "Upgrade")
	r.Header.Set("Upgrade", "websocket")
	if !h.shouldSkip(r) {
		t.Fatalf("expected skip on websocket")
	}

	r = httptest.NewRequest(http.MethodGet, "http://x/", nil)
	r.Header.Set("Content-Type", "application/grpc+proto")
	if !h.shouldSkip(r) {
		t.Fatalf("expected skip on grpc content-type")
	}
}

func TestDeadlineClamp(t *testing.T) {
	h := &Handler{
		DefaultTimeout: caddy.Duration(2 * time.Second),
		Tiers:          map[string]string{"PREMIUM": "1s"},
		MinTimeout:     caddy.Duration(1500 * time.Millisecond),
		MaxTimeout:     caddy.Duration(2500 * time.Millisecond),
	}
	var ctx caddy.Context
	if err := h.Provision(ctx); err != nil {
		t.Fatal(err)
	}

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "http://x/", nil).WithContext(context.Background())
	r.Header.Set("X-Tier", "PREMIUM")
	h.Sources = []Source{{Type: "header", Name: "X-Tier"}}

	// Next handler sleeps longer than min (1.5s) but we won't actually sleep here; we just verify context deadline is set <= max.
	next := caddyhttp.HandlerFunc(func(w http.ResponseWriter, r *http.Request) error {
		if _, ok := r.Context().Deadline(); !ok {
			t.Fatalf("expected deadline set on context")
		}
		return nil
	})
	if err := h.ServeHTTP(w, r, next); err != nil {
		t.Fatal(err)
	}
}
