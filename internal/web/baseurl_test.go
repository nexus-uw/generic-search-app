package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBaseURLPublicURLWins(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://internal:8080/opensearch.xml", nil)
	req.Host = "internal:8080"
	req.Header.Set("X-Forwarded-Proto", "https")
	req.Header.Set("X-Forwarded-Host", "search.example.com")

	got := BaseURL(req, "https://search.example.com/")
	if got != "https://search.example.com" {
		t.Fatalf("BaseURL = %q, want https://search.example.com", got)
	}
}

func TestBaseURLForwardedHeaders(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/opensearch.xml", nil)
	req.Host = "127.0.0.1:8080"
	req.Header.Set("X-Forwarded-Proto", "https, http")
	req.Header.Set("X-Forwarded-Host", "search.example.com, internal:8080")

	got := BaseURL(req, "")
	if got != "https://search.example.com" {
		t.Fatalf("BaseURL = %q, want https://search.example.com", got)
	}
}

func TestBaseURLFallsBackToRequestHost(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://search.example.com/opensearch.xml", nil)
	req.Host = "search.example.com"

	got := BaseURL(req, "")
	if got != "http://search.example.com" {
		t.Fatalf("BaseURL = %q, want http://search.example.com", got)
	}
}

func TestBaseURLIgnoresInvalidPublicURL(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://search.example.com/", nil)
	req.Host = "search.example.com"

	got := BaseURL(req, "not a url")
	if got != "http://search.example.com" {
		t.Fatalf("BaseURL = %q, want request host fallback", got)
	}
}
