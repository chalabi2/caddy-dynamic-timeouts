# Caddy Request Deadline

[![codecov](https://codecov.io/gh/chalabi2/caddy-dynamic-timeouts/graph/badge.svg?token=W71Y605KOZ)](https://codecov.io/gh/chalabi2/caddy-dynamic-timeouts)
[![Go Report Card](https://goreportcard.com/badge/github.com/chalabi2/caddy-request-deadline)](https://goreportcard.com/report/github.com/chalabi2/caddy-request-deadline)
[![Go Reference](https://pkg.go.dev/badge/github.com/chalabi2/caddy-request-deadline.svg)](https://pkg.go.dev/github.com/chalabi2/caddy-request-deadline)

A Caddy v2 HTTP handler that applies dynamic per-request deadlines (timeouts) and optional per-response body write deadlines, based on user tier or other request-derived signals. Configure once at the site level and have all downstream handlers (e.g., `reverse_proxy`) respect the time budget via request context.

> Note: This is not an official repository of the Caddy Web Server organization.

## Features

- Dynamic per-request deadlines based on sources:
  - Placeholder (e.g., `{http.auth.user.tier}`)
  - Header, query param, cookie, or literal
- Tier → timeout mapping with min/max clamping
- Optional per-response body write deadline (caps streaming duration)
- Skips WebSocket and gRPC requests (configurable), and specific methods
- Optional observability headers: `X-Plan-Tier`, `X-Request-Timeout-Seconds`, `X-Request-Deadline-At`, `X-Response-Body-Deadline-At`

## Installation

Build Caddy with this plugin using xcaddy:

```bash
xcaddy build --with github.com/chalabi2/caddy-request-deadline
```

Or pin a version:

```bash
xcaddy build --with github.com/chalabi2/caddy-request-deadline@v0.1.0
```

## Quick Start

```caddy
example.com {
    route {
        # Apply deadlines after auth and before proxying
        request_deadline {
            from placeholder {http.auth.user.tier}
            default 5s
            tiers {
                FREE 1s
                BASIC 3s
                PREMIUM 5s
                ENTERPRISE 8s
            }
            min_timeout 500ms
            max_timeout 10s
            skip {
                websocket
                grpc
                methods OPTIONS
            }
            add_headers
            # Optional per-response body deadline (caps streaming)
            body_default 0s
            body_tiers { PREMIUM 10s ENTERPRISE 30s }
            enforce_body true
            body_status 200 206
        }

        reverse_proxy localhost:8080
    }
}
```

## JSON Configuration

```json
{
  "handler": "request_deadline",
  "from": [
    { "type": "placeholder", "value": "{http.auth.user.tier}" },
    { "type": "header", "name": "X-User-Tier" },
    { "type": "query", "name": "tier" },
    { "type": "cookie", "name": "tier" }
  ],
  "default_timeout": "5s",
  "tiers": { "FREE": "1s", "BASIC": "3s", "PREMIUM": "5s" },
  "min_timeout": "500ms",
  "max_timeout": "10s",
  "skip": { "websocket": true, "grpc": true, "methods": ["OPTIONS"] },
  "add_headers": true,
  "body_default": "0s",
  "body_tiers": { "PREMIUM": "10s", "ENTERPRISE": "30s" },
  "enforce_body": true,
  "body_status": [200, 206]
}
```

## Behavior

- The selected timeout is applied via `context.WithTimeout`. Downstream modules (e.g., `reverse_proxy`) respect it and cancel upstream work when time is up. If headers were not sent yet, a 504 is returned.
- When enabled, the per-response body deadline sets a server write deadline at header write time. This caps the duration of streaming responses. Clients may observe partial bodies when the deadline is reached.

## Testing

- Unit tests cover tier resolution, skip logic, and duration clamping.
- Integration tests (using `caddytest`) validate 504 behavior when upstream exceeds the deadline, success when within budget, and body deadline enforcement with a streaming upstream.

Run tests:

```bash
bash -c "go test ./... -v"
```

## Requirements

- Caddy v2.7.0+
- Go 1.21+

## License

MIT
