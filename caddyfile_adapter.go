package requestdeadline

import (
	"github.com/caddyserver/caddy/v2/caddyconfig/httpcaddyfile"
	"github.com/caddyserver/caddy/v2/modules/caddyhttp"
)

// Register the Caddyfile directive for this handler.
func init() {
	httpcaddyfile.RegisterHandlerDirective("request_deadline", func(h httpcaddyfile.Helper) (caddyhttp.MiddlewareHandler, error) {
		var hd Handler
		if err := hd.UnmarshalCaddyfile(h.Dispenser); err != nil {
			return nil, err
		}
		return &hd, nil
	})
}
