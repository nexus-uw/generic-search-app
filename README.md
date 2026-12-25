# Generic Search

A fast, lightweight, mobile-first search web application written in Go. It uses the standard library only (`net/http`, `html/template`), serves plain HTTP, and is meant to run behind a reverse proxy such as Caddy.

The app ships with an in-memory sample provider so it works immediately. Additional backends plug in through a small provider registry and the `SEARCH_PROVIDER` environment variable.

## Features

- Server-rendered HTML with inline CSS and automatic dark/light theme (`prefers-color-scheme`)
- Bookmarkable searches: `/?q=<query>` and `/search?q=<query>`
- Firefox / OpenSearch integration via `/opensearch.xml`
- `/healthz` health endpoint
- No authentication
- Configurable listen address (`LISTEN_ADDR`, default `:8080`)
- Provider selection with `SEARCH_PROVIDER` (default `sample`)
- Public origin from `PUBLIC_URL`, or from `X-Forwarded-Proto` / `X-Forwarded-Host` / `Host`

## Provider interface

```go
type Result struct {
    Title    string
    URL      string
    Snippet  string
    Metadata map[string]string
}

type Provider interface {
    Search(ctx context.Context, query string) ([]Result, error)
}
```

The built-in sample provider returns generic entries with `https://example.com/` URLs. It is registered as `sample` (alias `memory`).

## Adding a provider

Implement `Provider`, register a constructor, and select it at startup. The HTTP server does not need to change.

```go
package exampleapi

import (
    "context"

    "github.com/nexus-uw/generic-search-app/internal/search"
)

func init() {
    search.MustRegister("exampleapi", New)
}

func New(cfg search.Config) (search.Provider, error) {
    endpoint := cfg.Lookup("EXAMPLE_API_URL")
    if endpoint == "" {
        endpoint = "https://api.example.com/search"
    }
    return &Provider{endpoint: endpoint}, nil
}

type Provider struct {
    endpoint string
}

func (p *Provider) Search(ctx context.Context, query string) ([]search.Result, error) {
    return []search.Result{{
        Title:   "Example API",
        URL:     "https://example.com/docs/providers",
        Snippet: "Results from " + p.endpoint + " for " + query,
    }}, nil
}
```

Blank-import the package from `main` so `init` runs:

```go
import _ "github.com/nexus-uw/generic-search-app/internal/exampleapi"
```

Then start the process with:

```bash
SEARCH_PROVIDER=exampleapi EXAMPLE_API_URL=https://api.example.com/search go run .
```

If `SEARCH_PROVIDER` names an unregistered backend, the process exits at startup and lists the registered providers.

## Run locally

Requires Go 1.22+.

```bash
go test -count=1 ./...
go run .
```

Open [http://localhost:8080](http://localhost:8080) or search directly:

```
http://localhost:8080/?q=docs
http://localhost:8080/search?q=opensearch
```

Optional environment variables:

| Variable | Default | Purpose |
| --- | --- | --- |
| `LISTEN_ADDR` | `:8080` | HTTP listen address |
| `SEARCH_PROVIDER` | `sample` | Registered search backend (`sample` or `memory` for the built-in provider) |
| `PUBLIC_URL` | unset | Canonical origin used in OpenSearch templates, e.g. `https://search.example.com` |

## Run with Docker

```bash
docker compose up --build
```

Or without Compose:

```bash
docker build -t generic-search .
docker run --rm -p 8080:8080 generic-search
```

The image runs as a non-root user and listens on `:8080`. Docker and Compose probe container health with the binary itself:

```bash
/usr/local/bin/search -healthcheck
```

That flag issues `GET /healthz` against `LISTEN_ADDR` and exits `0` only on HTTP 200, so the runtime image does not need `curl` or `wget`.

## Reverse proxy (Caddy)

The process speaks plain HTTP. Terminate TLS at the proxy and forward the original host and scheme.

Example Caddyfile for `search.example.com`:

```
search.example.com {
    reverse_proxy 127.0.0.1:8080
}
```

Caddy sets `X-Forwarded-Proto` and `X-Forwarded-Host` automatically. You can also pin the public origin:

```bash
PUBLIC_URL=https://search.example.com LISTEN_ADDR=:8080 ./search
```

With Compose, set `PUBLIC_URL` in `docker-compose.yml` or the environment when the app is published at `https://search.example.com`.

## Add to Firefox

1. Open `https://search.example.com` (or `http://localhost:8080` while testing).
2. Firefox detects the OpenSearch description advertised in the page `<head>`.
3. Use the address bar’s search-engine control, or the page actions menu, and choose **Add Search Engine**.
4. After it is installed, type a keyword or use the search bar to query this site. Searches go to `/?q=…`.

The description document is served at `/opensearch.xml` with `Content-Type: application/opensearchdescription+xml; charset=utf-8`.

## Health check

```bash
curl -fsS http://localhost:8080/healthz
```

The response body is `ok`.

The same endpoint is used by the container health check. From a running container:

```bash
docker inspect --format '{{.State.Health.Status}}' <container>
```

A healthy container reports `healthy`.
