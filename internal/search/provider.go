package search

import "context"

// Result is a generic search hit returned by any Provider.
type Result struct {
	Title    string
	URL      string
	Snippet  string
	Metadata map[string]string
}

// Provider is a pluggable search backend.
type Provider interface {
	Search(ctx context.Context, query string) ([]Result, error)
}
