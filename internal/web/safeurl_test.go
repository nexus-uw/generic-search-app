package web

import (
	"html/template"
	"testing"
)

func TestSafeResultURLAllowlistsHTTPAndMagnet(t *testing.T) {
	cases := []string{
		"http://example.com/docs",
		"https://example.com/docs/getting-started",
		"HTTPS://example.com/docs",
		"  https://example.com/trimmed  ",
		"magnet:?xt=urn:btih:0123456789abcdef0123456789abcdef01234567&dn=Example+Item",
		"MAGNET:?xt=urn:btih:0123456789abcdef0123456789abcdef01234567&dn=Example+Item",
		"  magnet:?xt=urn:btih:0123456789abcdef0123456789abcdef01234567  ",
	}
	for _, raw := range cases {
		got := safeResultURL(raw)
		u, ok := got.(template.URL)
		if !ok {
			t.Errorf("safeResultURL(%q) type %T, want template.URL", raw, got)
			continue
		}
		if string(u) == "" {
			t.Errorf("safeResultURL(%q) returned empty template.URL", raw)
		}
		if !linkableResultURL(raw) {
			t.Errorf("linkableResultURL(%q) = false, want true", raw)
		}
	}
}

func TestSafeResultURLRejectsUnsafeSchemes(t *testing.T) {
	cases := []string{
		`javascript:alert(1)`,
		`JAVASCRIPT:alert(1)`,
		`data:text/html,<script>alert(1)</script>`,
		`vbscript:msgbox(1)`,
		`file:///etc/passwd`,
		`http:example.com`,
		`https://`,
		`/relative/path`,
		`//example.com/proto-relative`,
		``,
		`   `,
		"magnet:?xt=urn:btih:abc\nonclick=alert(1)",
	}
	for _, raw := range cases {
		got := safeResultURL(raw)
		if _, ok := got.(template.URL); ok {
			t.Errorf("safeResultURL(%q) wrapped disallowed URL as template.URL", raw)
		}
		if linkableResultURL(raw) {
			t.Errorf("linkableResultURL(%q) = true, want false", raw)
		}
	}
}

func TestAllowlistedResultURLTrimsAndPreservesValue(t *testing.T) {
	got, ok := allowlistedResultURL("  magnet:?xt=urn:btih:0123456789abcdef0123456789abcdef01234567&dn=Example+Item  ")
	if !ok {
		t.Fatal("expected magnet URL to be allowlisted")
	}
	want := "magnet:?xt=urn:btih:0123456789abcdef0123456789abcdef01234567&dn=Example+Item"
	if got != want {
		t.Fatalf("allowlistedResultURL trimmed = %q, want %q", got, want)
	}
}
