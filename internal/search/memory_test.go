package search

import (
	"context"
	"errors"
	"testing"
)

func TestMemoryProviderImplementsProvider(t *testing.T) {
	var p Provider = NewMemoryProvider(SampleDocuments())
	if p == nil {
		t.Fatal("expected provider")
	}
}

func TestSampleDocumentsUseExampleDotCom(t *testing.T) {
	docs := SampleDocuments()
	if len(docs) == 0 {
		t.Fatal("expected sample documents")
	}
	for _, doc := range docs {
		if doc.Title == "" || doc.URL == "" || doc.Snippet == "" {
			t.Errorf("incomplete sample document: %+v", doc)
		}
		if !containsExampleHost(doc.URL) {
			t.Errorf("sample URL must use example.com, got %q", doc.URL)
		}
	}
}

func containsExampleHost(raw string) bool {
	return len(raw) >= len("https://example.com") && (raw == "https://example.com/" ||
		len(raw) > len("https://example.com/") && raw[:len("https://example.com/")] == "https://example.com/")
}

func TestMemoryProviderSearchMatchesTokens(t *testing.T) {
	p := NewMemoryProvider(SampleDocuments())
	ctx := context.Background()

	results, err := p.Search(ctx, "opensearch firefox")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(results) == 0 {
		t.Fatal("expected at least one match for opensearch firefox")
	}
	found := false
	for _, r := range results {
		if r.Title == "OpenSearch Description" {
			found = true
			if r.URL != "https://example.com/docs/opensearch" {
				t.Errorf("unexpected URL %q", r.URL)
			}
			if r.Metadata["kind"] != "docs" {
				t.Errorf("expected metadata kind=docs, got %#v", r.Metadata)
			}
		}
	}
	if !found {
		t.Fatalf("expected OpenSearch Description in results: %+v", results)
	}
}

func TestMemoryProviderSearchIsCaseInsensitive(t *testing.T) {
	p := NewMemoryProvider([]Result{
		{Title: "Hello World", URL: "https://example.com/hello", Snippet: "Greeting"},
	})
	results, err := p.Search(context.Background(), "HELLO")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("got %d results, want 1", len(results))
	}
}

func TestMemoryProviderEmptyQueryReturnsNoResults(t *testing.T) {
	p := NewMemoryProvider(SampleDocuments())
	for _, q := range []string{"", "   ", "\t"} {
		results, err := p.Search(context.Background(), q)
		if err != nil {
			t.Fatalf("Search(%q): %v", q, err)
		}
		if len(results) != 0 {
			t.Errorf("Search(%q) returned %d results, want 0", q, len(results))
		}
	}
}

func TestMemoryProviderNoMatch(t *testing.T) {
	p := NewMemoryProvider(SampleDocuments())
	results, err := p.Search(context.Background(), "zzzz-not-present")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(results) != 0 {
		t.Fatalf("got %d results, want 0", len(results))
	}
}

func TestMemoryProviderRequiresAllTokens(t *testing.T) {
	p := NewMemoryProvider([]Result{
		{Title: "Alpha", URL: "https://example.com/a", Snippet: "one"},
		{Title: "Beta", URL: "https://example.com/b", Snippet: "two"},
	})
	results, err := p.Search(context.Background(), "alpha two")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(results) != 0 {
		t.Fatalf("AND matching should reject partial hits, got %+v", results)
	}
}

func TestMemoryProviderCanceledContext(t *testing.T) {
	p := NewMemoryProvider(SampleDocuments())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := p.Search(ctx, "example")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context.Canceled", err)
	}
}

func TestMemoryProviderDoesNotMutateInput(t *testing.T) {
	docs := []Result{{
		Title:    "Mutable",
		URL:      "https://example.com/m",
		Snippet:  "copy",
		Metadata: map[string]string{"k": "v"},
	}}
	p := NewMemoryProvider(docs)
	docs[0].Title = "Changed"
	docs[0].Metadata["k"] = "mutated"

	results, err := p.Search(context.Background(), "mutable")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("got %d results, want 1", len(results))
	}
	if results[0].Title != "Mutable" {
		t.Errorf("title = %q, want original copy", results[0].Title)
	}
	if results[0].Metadata["k"] != "v" {
		t.Errorf("metadata mutated: %#v", results[0].Metadata)
	}

	results[0].Metadata["k"] = "from-result"
	again, err := p.Search(context.Background(), "mutable")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if again[0].Metadata["k"] != "v" {
		t.Errorf("provider state leaked through result metadata: %#v", again[0].Metadata)
	}
}
