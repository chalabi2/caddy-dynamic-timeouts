package requestdeadline

import (
	"strconv"
	"time"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
)

// UnmarshalCaddyfile implements caddyfile unmarshalling for the handler.
func (h *Handler) UnmarshalCaddyfile(d *caddyfile.Dispenser) error {
	for d.Next() {
		for d.NextBlock(0) {
			switch d.Val() {
			case "from":
				for d.NextArg() {
					switch d.Val() {
					case "placeholder":
						if !d.NextArg() {
							return d.ArgErr()
						}
						h.Sources = append(h.Sources, Source{Type: "placeholder", Value: d.Val()})
					case "header":
						if !d.NextArg() {
							return d.ArgErr()
						}
						h.Sources = append(h.Sources, Source{Type: "header", Name: d.Val()})
					case "query":
						if !d.NextArg() {
							return d.ArgErr()
						}
						h.Sources = append(h.Sources, Source{Type: "query", Name: d.Val()})
					case "cookie":
						if !d.NextArg() {
							return d.ArgErr()
						}
						h.Sources = append(h.Sources, Source{Type: "cookie", Name: d.Val()})
					case "literal":
						if !d.NextArg() {
							return d.ArgErr()
						}
						h.Sources = append(h.Sources, Source{Type: "literal", Value: d.Val()})
					}
				}
			case "default":
				if !d.NextArg() {
					return d.ArgErr()
				}
				dur, err := time.ParseDuration(d.Val())
				if err != nil {
					return d.Errf("invalid default duration %q", d.Val())
				}
				h.DefaultTimeout = caddy.Duration(dur)
			case "min_timeout":
				if !d.NextArg() {
					return d.ArgErr()
				}
				dur, err := time.ParseDuration(d.Val())
				if err != nil {
					return d.Errf("invalid min_timeout %q", d.Val())
				}
				h.MinTimeout = caddy.Duration(dur)
			case "max_timeout":
				if !d.NextArg() {
					return d.ArgErr()
				}
				dur, err := time.ParseDuration(d.Val())
				if err != nil {
					return d.Errf("invalid max_timeout %q", d.Val())
				}
				h.MaxTimeout = caddy.Duration(dur)
			case "tiers":
				for d.NextBlock(1) {
					key := d.Val()
					if !d.NextArg() {
						return d.ArgErr()
					}
					if h.Tiers == nil {
						h.Tiers = map[string]string{}
					}
					h.Tiers[key] = d.Val()
				}
			case "body_default":
				if !d.NextArg() {
					return d.ArgErr()
				}
				dur, err := time.ParseDuration(d.Val())
				if err != nil {
					return d.Errf("invalid body_default %q", d.Val())
				}
				h.BodyDefault = caddy.Duration(dur)
			case "body_tiers":
				for d.NextBlock(1) {
					key := d.Val()
					if !d.NextArg() {
						return d.ArgErr()
					}
					if h.BodyTiers == nil {
						h.BodyTiers = map[string]string{}
					}
					h.BodyTiers[key] = d.Val()
				}
			case "enforce_body":
				// boolean flag; default true if present without arg
				if d.NextArg() {
					v := d.Val()
					h.EnforceBody = v == "true" || v == "on" || v == "1"
				} else {
					h.EnforceBody = true
				}
			case "body_status":
				for d.NextArg() {
					iv, err := strconv.Atoi(d.Val())
					if err != nil {
						return d.Errf("invalid status %q", d.Val())
					}
					h.BodyStatuses = append(h.BodyStatuses, iv)
				}
			case "skip":
				for d.NextBlock(1) {
					switch d.Val() {
					case "websocket":
						// default true if present; allow optional explicit bool
						if d.NextArg() {
							h.Skip.WebSocket = d.Val() == "true" || d.Val() == "on" || d.Val() == "1"
						} else {
							h.Skip.WebSocket = true
						}
					case "grpc":
						if d.NextArg() {
							h.Skip.GRPC = d.Val() == "true" || d.Val() == "on" || d.Val() == "1"
						} else {
							h.Skip.GRPC = true
						}
					case "methods":
						for d.NextArg() {
							h.Skip.Methods = append(h.Skip.Methods, d.Val())
						}
					}
				}
			case "add_headers":
				h.AddHeaders = true
			}
		}
	}
	return nil
}
