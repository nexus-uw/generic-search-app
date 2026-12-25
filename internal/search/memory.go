package search

import (
	"context"
	"strings"
	"unicode"
)

// MemoryProvider is an in-memory Provider that matches query tokens against
// each document's title, URL, snippet, and metadata values.
type MemoryProvider struct {
	docs []Result
}

// NewMemoryProvider returns a Provider backed by a copy of docs.
func NewMemoryProvider(docs []Result) *MemoryProvider {
	copied := make([]Result, len(docs))
	for i, doc := range docs {
		copied[i] = cloneResult(doc)
	}
	return &MemoryProvider{docs: copied}
}

// SampleDocuments returns generic placeholder entries that use example.com URLs.
func SampleDocuments() []Result {
	return []Result{
		{
			Title:   "Example Domain",
			URL:     "https://example.com/",
			Snippet: "This domain is for use in illustrative examples in documents.",
			Metadata: map[string]string{
				"source": "sample",
				"kind":   "homepage",
			},
		},
		{
			Title:   "Example Documentation",
			URL:     "https://example.com/docs",
			Snippet: "Placeholder documentation for configuring and running the generic search service.",
			Metadata: map[string]string{
				"source": "sample",
				"kind":   "docs",
			},
		},
		{
			Title:   "Getting Started Guide",
			URL:     "https://example.com/docs/getting-started",
			Snippet: "Install, start, and open the search application in a browser.",
			Metadata: map[string]string{
				"source": "sample",
				"kind":   "guide",
			},
		},
		{
			Title:   "Search Query Parameters",
			URL:     "https://example.com/docs/query-parameters",
			Snippet: "Bookmarkable searches use the q query parameter on / and /search.",
			Metadata: map[string]string{
				"source": "sample",
				"kind":   "docs",
			},
		},
		{
			Title:   "Provider Interface",
			URL:     "https://example.com/docs/providers",
			Snippet: "Plug in any search backend by implementing the Provider interface.",
			Metadata: map[string]string{
				"source": "sample",
				"kind":   "docs",
			},
		},
		{
			Title:   "OpenSearch Description",
			URL:     "https://example.com/docs/opensearch",
			Snippet: "Firefox can install this site as a search engine from /opensearch.xml.",
			Metadata: map[string]string{
				"source": "sample",
				"kind":   "docs",
			},
		},
		{
			Title:   "Health Check Endpoint",
			URL:     "https://example.com/docs/healthz",
			Snippet: "The /healthz endpoint reports that the process is ready to serve traffic.",
			Metadata: map[string]string{
				"source": "sample",
				"kind":   "ops",
			},
		},
		{
			Title:   "Reverse Proxy Setup",
			URL:     "https://example.com/docs/reverse-proxy",
			Snippet: "Run the HTTP service behind a reverse proxy such as Caddy at search.example.com.",
			Metadata: map[string]string{
				"source": "sample",
				"kind":   "ops",
			},
		},
		{
			Title:   "Sample Catalog Item",
			URL:     "https://example.com/catalog/item-1",
			Snippet: "A generic catalog entry used to demonstrate title, URL, and snippet fields.",
			Metadata: map[string]string{
				"source": "sample",
				"kind":   "catalog",
			},
		},
		{
			Title:   "Another Sample Record",
			URL:     "https://example.com/catalog/item-2",
			Snippet: "Additional placeholder content so multi-result searches have more than one hit.",
			Metadata: map[string]string{
				"source": "sample",
				"kind":   "catalog",
			},
		},
	}
}

// Search returns documents that contain every query token. An empty query
// yields no results. Matching is case-insensitive.
func (p *MemoryProvider) Search(ctx context.Context, query string) ([]Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	tokens := tokenize(query)
	if len(tokens) == 0 {
		return []Result{}, nil
	}

	var hits []Result
	for _, doc := range p.docs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if matchesAll(doc, tokens) {
			hits = append(hits, cloneResult(doc))
		}
	}
	if hits == nil {
		hits = []Result{}
	}
	return hits, nil
}

func matchesAll(doc Result, tokens []string) bool {
	haystack := documentText(doc)
	for _, token := range tokens {
		if !strings.Contains(haystack, token) {
			return false
		}
	}
	return true
}

func documentText(doc Result) string {
	var b strings.Builder
	b.WriteString(doc.Title)
	b.WriteByte(' ')
	b.WriteString(doc.URL)
	b.WriteByte(' ')
	b.WriteString(doc.Snippet)
	for k, v := range doc.Metadata {
		b.WriteByte(' ')
		b.WriteString(k)
		b.WriteByte(' ')
		b.WriteString(v)
	}
	return strings.ToLower(b.String())
}

func tokenize(query string) []string {
	fields := strings.FieldsFunc(strings.ToLower(strings.TrimSpace(query)), func(r rune) bool {
		return unicode.IsSpace(r)
	})
	if len(fields) == 0 {
		return nil
	}
	return fields
}

func cloneResult(doc Result) Result {
	out := Result{
		Title:   doc.Title,
		URL:     doc.URL,
		Snippet: doc.Snippet,
	}
	if len(doc.Metadata) > 0 {
		out.Metadata = make(map[string]string, len(doc.Metadata))
		for k, v := range doc.Metadata {
			out.Metadata[k] = v
		}
	}
	return out
}
