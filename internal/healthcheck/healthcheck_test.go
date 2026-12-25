package healthcheck

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestURLFromListenAddr(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{in: "", want: "http://127.0.0.1:8080/healthz"},
		{in: ":8080", want: "http://127.0.0.1:8080/healthz"},
		{in: "0.0.0.0:8080", want: "http://127.0.0.1:8080/healthz"},
		{in: "[::]:9090", want: "http://127.0.0.1:9090/healthz"},
		{in: "127.0.0.1:18080", want: "http://127.0.0.1:18080/healthz"},
		{in: "localhost:8080", want: "http://localhost:8080/healthz"},
		{in: "8080", want: "http://127.0.0.1:8080/healthz"},
	}
	for _, tt := range tests {
		got, err := URL(tt.in)
		if err != nil {
			t.Errorf("URL(%q): %v", tt.in, err)
			continue
		}
		if got != tt.want {
			t.Errorf("URL(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestURLInvalidListenAddr(t *testing.T) {
	if _, err := URL("127.0.0.1"); err == nil {
		t.Fatal("expected error for address without a port")
	}
}

func TestProbeOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/healthz" {
			t.Errorf("path = %q, want /healthz", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	}))
	defer srv.Close()

	addr := strings.TrimPrefix(srv.URL, "http://")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := Probe(ctx, addr); err != nil {
		t.Fatalf("Probe: %v", err)
	}
}

func TestProbeNonOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	addr := strings.TrimPrefix(srv.URL, "http://")
	err := Probe(context.Background(), addr)
	if err == nil {
		t.Fatal("expected error for non-200 response")
	}
	if !strings.Contains(err.Error(), "HTTP 503") {
		t.Fatalf("error = %q, want HTTP 503", err)
	}
}

func TestProbeUnreachable(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	if err := Probe(ctx, "127.0.0.1:1"); err == nil {
		t.Fatal("expected error when nothing is listening")
	}
}
