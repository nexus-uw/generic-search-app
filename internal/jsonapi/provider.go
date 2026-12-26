package jsonapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
	"strconv"

	"github.com/nexus-uw/generic-search-app/internal/search"
)

func formatBytesGB(raw string) string {
	b, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return raw
	}
	return fmt.Sprintf("%.2f GB", float64(b)/(1024*1024*1024)) // use 1e9 for decimal GB
}

func formatUnixDate(raw string) string {
	sec, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return raw
	}
	return time.Unix(sec, 0).UTC().Format("2006-01-02")
}

func init() {
	search.MustRegister("torrent", New)
}

type Provider struct {
	baseURL string
	client  *http.Client
}

type queryResult struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	InfoHash string `json:"info_hash"`
	Leechers string `json:"leechers"`
	Seeders  string `json:"seeders"`
	Size     string `json:"size"`
	Added    string `json:"added"`
}

func New(cfg search.Config) (search.Provider, error) {
	return &Provider{
		baseURL: "https://apibay.org/q.php",
		client:  &http.Client{Timeout: 10 * time.Second},
	}, nil
}

func (p *Provider) Search(ctx context.Context, query string) ([]search.Result, error) {
	u, err := url.Parse(p.baseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid base URL: %w", err)
	}
	q := u.Query()
	q.Set("q", query)
	q.Set("cat", "0")
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("upstream returned HTTP %d", resp.StatusCode)
	}

	var items []queryResult
	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
		return nil, fmt.Errorf("decode json: %w", err)
	}

	results := make([]search.Result, 0, len(items))
	for _, item := range items {
		results = append(results, search.Result{
			Title:   item.Name,
			URL:     fmt.Sprintf("magnet:?xt=urn:btih:%s&dn=%s", item.InfoHash, url.QueryEscape(item.Name)),
			Snippet: fmt.Sprintf("Seeders=%s Size=%s Added=%s", item.Seeders, formatBytesGB(item.Size), formatUnixDate(item.Added)),			Metadata: map[string]string{
				"source": "torrent",
			},
		})
	}
	return results, nil
}
