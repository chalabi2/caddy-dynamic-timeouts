package requestdeadline

import "github.com/caddyserver/caddy/v2"

func init() {
	caddy.RegisterModule(Handler{})
}
