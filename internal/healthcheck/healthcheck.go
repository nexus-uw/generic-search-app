package healthcheck

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	// DefaultListenAddr matches the server default when LISTEN_ADDR is unset.
	DefaultListenAddr = ":8080"
	defaultTimeout    = 2 * time.Second
)

// URL returns the local /healthz URL for a server listen address.
// Wildcard hosts such as ":8080", "0.0.0.0:8080", and "[::]:8080" are probed
// on 127.0.0.1 so container health checks do not depend on external routing.
func URL(listenAddr string) (string, error) {
	listenAddr = strings.TrimSpace(listenAddr)
	if listenAddr == "" {
		listenAddr = DefaultListenAddr
	}

	host, port, err := splitListenAddr(listenAddr)
	if err != nil {
		return "", err
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	return "http://" + net.JoinHostPort(host, port) + "/healthz", nil
}

// Probe GETs /healthz on listenAddr and succeeds only when the response is HTTP 200.
func Probe(ctx context.Context, listenAddr string) error {
	target, err := URL(listenAddr)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return err
	}

	client := &http.Client{Timeout: defaultTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("healthcheck: %w", err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("healthcheck: %s returned HTTP %d", target, resp.StatusCode)
	}
	return nil
}

func splitListenAddr(listenAddr string) (string, string, error) {
	if !strings.Contains(listenAddr, ":") {
		if _, err := strconv.Atoi(listenAddr); err != nil {
			return "", "", fmt.Errorf("healthcheck: invalid LISTEN_ADDR %q", listenAddr)
		}
		return "", listenAddr, nil
	}
	host, port, err := net.SplitHostPort(listenAddr)
	if err != nil {
		return "", "", fmt.Errorf("healthcheck: invalid LISTEN_ADDR %q: %w", listenAddr, err)
	}
	if port == "" {
		return "", "", fmt.Errorf("healthcheck: LISTEN_ADDR %q is missing a port", listenAddr)
	}
	return host, port, nil
}
