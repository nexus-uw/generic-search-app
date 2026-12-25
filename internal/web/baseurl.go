package web

import (
	"net/http"
	"net/url"
	"strings"
)

// BaseURL returns the public origin used in OpenSearch templates.
// PUBLIC_URL wins when set. Otherwise the origin is derived from
// X-Forwarded-Proto / X-Forwarded-Host, then r.Host.
func BaseURL(r *http.Request, publicURL string) string {
	if origin := normalizePublicURL(publicURL); origin != "" {
		return origin
	}

	proto := firstHeaderValue(r.Header.Get("X-Forwarded-Proto"))
	if proto == "" {
		if r.TLS != nil {
			proto = "https"
		} else {
			proto = "http"
		}
	}

	host := firstHeaderValue(r.Header.Get("X-Forwarded-Host"))
	if host == "" {
		host = r.Host
	}
	if host == "" {
		host = "localhost"
	}

	return proto + "://" + host
}

func normalizePublicURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}
	u.Path = ""
	u.RawPath = ""
	u.RawQuery = ""
	u.Fragment = ""
	return strings.TrimRight(u.String(), "/")
}

func firstHeaderValue(v string) string {
	if v == "" {
		return ""
	}
	part := strings.TrimSpace(strings.Split(v, ",")[0])
	return part
}
