package requestdeadline

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/modules/caddyhttp"
)

// Source defines where to read the tier or budget identifier from.
// Supported types: placeholder, header, query, cookie, literal.
type Source struct {
	Type  string `json:"type"`
	Name  string `json:"name,omitempty"`
	Value string `json:"value,omitempty"`
}

// Skip controls conditions under which the handler is bypassed.
type Skip struct {
	WebSocket bool     `json:"websocket,omitempty"`
	GRPC      bool     `json:"grpc,omitempty"`
	Methods   []string `json:"methods,omitempty"`
}

// Handler is a Caddy HTTP middleware that applies per-request context deadlines
// and optional per-response body write deadlines based on configurable rules.
type Handler struct {
	Sources        []Source          `json:"from,omitempty"`
	DefaultTimeout caddy.Duration    `json:"default_timeout,omitempty"`
	Tiers          map[string]string `json:"tiers,omitempty"`
	Skip           Skip              `json:"skip,omitempty"`
	AddHeaders     bool              `json:"add_headers,omitempty"`
	MinTimeout     caddy.Duration    `json:"min_timeout,omitempty"`
	MaxTimeout     caddy.Duration    `json:"max_timeout,omitempty"`

	// Per-response body write deadline (enforced after headers are written).
	// If zero, disabled. Can be tiered via BodyTiers.
	BodyDefault caddy.Duration    `json:"body_default,omitempty"`
	BodyTiers   map[string]string `json:"body_tiers,omitempty"`
	EnforceBody bool              `json:"enforce_body,omitempty"`
	// Optional filters: if provided, body deadline only applies when status matches any.
	BodyStatuses []int `json:"body_status,omitempty"`

	// compiled
	tierDur     map[string]time.Duration
	bodyTierDur map[string]time.Duration
}

// CaddyModule returns the module info.
func (Handler) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{ID: "http.handlers.request_deadline", New: func() caddy.Module { return new(Handler) }}
}

// Provision precomputes state.
func (h *Handler) Provision(caddy.Context) error {
	h.tierDur = make(map[string]time.Duration)
	for k, v := range h.Tiers {
		d, err := time.ParseDuration(v)
		if err != nil {
			return fmt.Errorf("parse tiers[%s]=%q: %w", k, v, err)
		}
		h.tierDur[strings.ToUpper(k)] = d
	}

	h.bodyTierDur = make(map[string]time.Duration)
	for k, v := range h.BodyTiers {
		d, err := time.ParseDuration(v)
		if err != nil {
			return fmt.Errorf("parse body_tiers[%s]=%q: %w", k, v, err)
		}
		h.bodyTierDur[strings.ToUpper(k)] = d
	}

	return nil
}

// Validate validates configuration. Keep permissive; all parsing done in Provision.
func (h *Handler) Validate() error { return nil }

// ServeHTTP applies the deadline(s) and delegates.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request, next caddyhttp.Handler) error {
	if h.shouldSkip(r) {
		return next.ServeHTTP(w, r)
	}

	tier := strings.TrimSpace(h.resolveTier(r))
	if tier == "" {
		tier = "__DEFAULT__"
	} else {
		tier = strings.ToUpper(tier)
	}

	// Per-request timeout selection and clamping.
	selected := time.Duration(h.DefaultTimeout)
	if d, ok := h.tierDur[tier]; ok {
		selected = d
	}
	if mt := time.Duration(h.MinTimeout); mt > 0 && selected < mt {
		selected = mt
	}
	if mx := time.Duration(h.MaxTimeout); mx > 0 && selected > mx {
		selected = mx
	}

	deadlineAt := time.Now().Add(selected)
	if h.AddHeaders && selected > 0 {
		w.Header().Set("X-Plan-Tier", tier)
		w.Header().Set("X-Request-Timeout-Seconds", strconv.FormatFloat(selected.Seconds(), 'f', 3, 64))
		w.Header().Set("X-Request-Deadline-At", deadlineAt.UTC().Format(time.RFC3339Nano))
	}

	ctx, cancel := context.WithTimeout(r.Context(), selected)
	defer cancel()
	r = r.WithContext(ctx)

	// Per-response body deadline configuration (optional).
	bodyTimeout := time.Duration(h.BodyDefault)
	if d, ok := h.bodyTierDur[tier]; ok {
		bodyTimeout = d
	}
	// Track whether headers were written to avoid double-writing on timeout.
	tracker := &headerTracker{ResponseWriter: w}
	var bw http.ResponseWriter = tracker
	if h.EnforceBody && bodyTimeout > 0 {
		bw = &bodyDeadlineWriter{
			ResponseWriter: bw,
			deadline:       bodyTimeout,
			statuses:       h.BodyStatuses,
			annotate:       h.AddHeaders,
		}
	}

	err := next.ServeHTTP(bw, r)
	if ctx.Err() == context.DeadlineExceeded {
		// If nothing was written yet, reply 504.
		if !tracker.wrote {
			http.Error(w, http.StatusText(http.StatusGatewayTimeout), http.StatusGatewayTimeout)
			return nil
		}
	}
	return err
}

// resolveTier returns the first non-empty string from configured sources.
func (h *Handler) resolveTier(r *http.Request) string {
	// Prefer placeholder via replacer first.
	if rep, ok := r.Context().Value(caddy.ReplacerCtxKey).(caddy.Replacer); ok {
		for _, s := range h.Sources {
			if s.Type == "placeholder" {
				if v := rep.ReplaceAll(s.Value, ""); v != "" {
					return v
				}
			}
		}
	}
	for _, s := range h.Sources {
		switch s.Type {
		case "header":
			if v := r.Header.Get(s.Name); v != "" {
				return v
			}
		case "query":
			if v := r.URL.Query().Get(s.Name); v != "" {
				return v
			}
		case "cookie":
			if c, err := r.Cookie(s.Name); err == nil && c != nil && c.Value != "" {
				return c.Value
			}
		case "literal":
			if s.Value != "" {
				return s.Value
			}
		}
	}
	return ""
}

// shouldSkip evaluates skip logic for websockets, grpc, and methods.
func (h *Handler) shouldSkip(r *http.Request) bool {
	if len(h.Skip.Methods) > 0 {
		for _, m := range h.Skip.Methods {
			if r.Method == m {
				return true
			}
		}
	}
	if h.Skip.WebSocket {
		if strings.Contains(strings.ToLower(r.Header.Get("Connection")), "upgrade") && strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
			return true
		}
	}
	if h.Skip.GRPC {
		if strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "application/grpc") {
			return true
		}
	}
	return false
}

// bodyDeadlineWriter sets a connection write deadline when headers are written.
type bodyDeadlineWriter struct {
	http.ResponseWriter
	deadline time.Duration
	statuses []int
	annotate bool
	setOnce  bool
}

func (b *bodyDeadlineWriter) shouldApplyForStatus(code int) bool {
	if len(b.statuses) == 0 {
		return true
	}
	for _, s := range b.statuses {
		if code == s {
			return true
		}
	}
	return false
}

func (b *bodyDeadlineWriter) WriteHeader(statusCode int) {
	if !b.setOnce && b.shouldApplyForStatus(statusCode) {
		// Attempt to set a write deadline for the underlying connection.
		if rc := http.NewResponseController(b.ResponseWriter); rc != nil {
			deadlineAt := time.Now().Add(b.deadline)
			_ = rc.SetWriteDeadline(deadlineAt)
			if b.annotate {
				b.Header().Set("X-Response-Body-Deadline-At", deadlineAt.UTC().Format(time.RFC3339Nano))
			}
		}
		b.setOnce = true
	}
	b.ResponseWriter.WriteHeader(statusCode)
}

// Preserve interfaces for compatibility with other middleware.
func (b *bodyDeadlineWriter) Unwrap() http.ResponseWriter { return b.ResponseWriter }

// headerTracker records if WriteHeader was called.
type headerTracker struct {
	http.ResponseWriter
	wrote bool
}

func (h *headerTracker) WriteHeader(code int) {
	h.wrote = true
	h.ResponseWriter.WriteHeader(code)
}
