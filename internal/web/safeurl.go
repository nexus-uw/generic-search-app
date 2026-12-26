package web

import (
	"html/template"
	"net/url"
	"strings"
	"unicode"
)

// allowedResultSchemes is the explicit href allowlist for search results.
// Go's html/template treats unknown schemes such as magnet: as unsafe and
// rewrites them to #ZgotmplZ, so allowlisted values are returned as template.URL.
var allowedResultSchemes = map[string]struct{}{
	"http":   {},
	"https":  {},
	"magnet": {},
}

// safeResultURL validates raw against the scheme allowlist.
// Allowlisted URLs are returned as template.URL so html/template preserves
// the scheme while still escaping attribute delimiters. Disallowed or
// malformed values are returned as a plain string so html/template can
// neutralize them instead of treating them as trusted URLs.
func safeResultURL(raw string) any {
	if sanitized, ok := allowlistedResultURL(raw); ok {
		return template.URL(sanitized)
	}
	return raw
}

func linkableResultURL(raw string) bool {
	_, ok := allowlistedResultURL(raw)
	return ok
}

func allowlistedResultURL(raw string) (string, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", false
	}
	for _, r := range trimmed {
		if r < 0x20 || r == 0x7f || unicode.IsSpace(r) {
			return "", false
		}
	}

	parsed, err := url.Parse(trimmed)
	if err != nil {
		return "", false
	}

	scheme := strings.ToLower(parsed.Scheme)
	if _, ok := allowedResultSchemes[scheme]; !ok {
		return "", false
	}

	switch scheme {
	case "http", "https":
		if parsed.Host == "" {
			return "", false
		}
	case "magnet":
		// Magnet URIs have no host; require the magnet: prefix after trim.
		if !strings.HasPrefix(strings.ToLower(trimmed), "magnet:") {
			return "", false
		}
	}

	return trimmed, true
}
