package web

import (
	"context"
	"encoding/xml"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nexus-uw/generic-search-app/internal/search"
)

type stubProvider struct {
	results []search.Result
	err     error
	lastQ   string
}

func (s *stubProvider) Search(ctx context.Context, query string) ([]search.Result, error) {
	s.lastQ = query
	if s.err != nil {
		return nil, s.err
	}
	return s.results, nil
}

func newTestHandler(p search.Provider, publicURL string) http.Handler {
	return New(Config{
		Provider:  p,
		PublicURL: publicURL,
		AppName:   "Search",
	})
}

func TestQueryParamOnRootAndSearchPath(t *testing.T) {
	p := &stubProvider{results: []search.Result{{
		Title:   "Getting Started Guide",
		URL:     "https://example.com/docs/getting-started",
		Snippet: "Install and start the app.",
	}}}
	h := newTestHandler(p, "")

	for _, path := range []string{"/?q=getting+started", "/search?q=getting+started"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("%s: status %d, want 200", path, rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "Getting Started Guide") {
			t.Errorf("%s: missing result title in body", path)
		}
		if p.lastQ != "getting started" {
			t.Errorf("%s: provider query = %q, want %q", path, p.lastQ, "getting started")
		}
		if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
			t.Errorf("%s: Content-Type %q", path, ct)
		}
	}
}

func TestEmptyQueryDoesNotSearch(t *testing.T) {
	p := &stubProvider{results: []search.Result{{Title: "Should not appear", URL: "https://example.com/"}}}
	h := newTestHandler(p, "")

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200", rec.Code)
	}
	if p.lastQ != "" {
		t.Fatalf("provider was called with %q", p.lastQ)
	}
	body := rec.Body.String()
	if strings.Contains(body, "Should not appear") {
		t.Fatal("empty query should not render results")
	}
	if !strings.Contains(body, `name="q"`) {
		t.Fatal("expected search form")
	}
}

func TestWhitespaceQueryIsTrimmed(t *testing.T) {
	p := &stubProvider{}
	h := newTestHandler(p, "")

	req := httptest.NewRequest(http.MethodGet, "/search?q=++docs++", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if p.lastQ != "docs" {
		t.Fatalf("provider query = %q, want docs", p.lastQ)
	}
}

func TestHTMLEscapingOfQueryAndResults(t *testing.T) {
	p := &stubProvider{results: []search.Result{{
		Title:   `<script>alert("title")</script>`,
		URL:     `https://example.com/?q="><img src=x onerror=alert(1)>`,
		Snippet: `<b>snippet</b> & more`,
		Metadata: map[string]string{
			"note": `<i>meta</i>`,
		},
	}}}
	h := newTestHandler(p, "")

	req := httptest.NewRequest(http.MethodGet, `/?q=<script>alert("q")</script>`, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	body := rec.Body.String()
	if strings.Contains(body, `<script>alert("q")</script>`) {
		t.Fatal("query was not escaped")
	}
	if strings.Contains(body, `<script>alert("title")</script>`) {
		t.Fatal("result title was not escaped")
	}
	if strings.Contains(body, `<b>snippet</b>`) {
		t.Fatal("snippet was not escaped")
	}
	if strings.Contains(body, `<i>meta</i>`) {
		t.Fatal("metadata was not escaped")
	}
	if strings.Contains(body, `"><img src=x onerror=alert(1)>`) {
		t.Fatal("result URL was not escaped")
	}
	if !strings.Contains(body, "&lt;script&gt;") {
		t.Fatal("expected escaped script tags in HTML")
	}
}

func TestSearchErrorRendersMessage(t *testing.T) {
	p := &stubProvider{err: errors.New("backend down")}
	h := newTestHandler(p, "")

	req := httptest.NewRequest(http.MethodGet, "/?q=docs", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Search failed") {
		t.Fatal("expected error message in HTML")
	}
}

func TestNoResultsMessage(t *testing.T) {
	p := &stubProvider{results: []search.Result{}}
	h := newTestHandler(p, "")

	req := httptest.NewRequest(http.MethodGet, "/?q=missing", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if !strings.Contains(rec.Body.String(), "No results") {
		t.Fatal("expected no-results message")
	}
}

func TestOpenSearchLinkInHead(t *testing.T) {
	h := newTestHandler(&stubProvider{}, "")
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	body := rec.Body.String()
	want := `<link rel="search" type="application/opensearchdescription+xml" title="Search" href="/opensearch.xml">`
	if !strings.Contains(body, want) {
		t.Fatalf("missing OpenSearch link tag in HTML head")
	}
	if !strings.Contains(body, "prefers-color-scheme") {
		t.Fatal("expected automatic dark/light theme CSS")
	}
}

func TestHealthz(t *testing.T) {
	h := newTestHandler(&stubProvider{}, "")

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /healthz status %d, want 200", rec.Code)
	}
	if got := strings.TrimSpace(rec.Body.String()); got != "ok" {
		t.Fatalf("GET /healthz body %q, want ok", got)
	}

	head := httptest.NewRequest(http.MethodHead, "/healthz", nil)
	headRec := httptest.NewRecorder()
	h.ServeHTTP(headRec, head)
	if headRec.Code != http.StatusOK {
		t.Fatalf("HEAD /healthz status %d, want 200", headRec.Code)
	}
}

func TestOpenSearchXML(t *testing.T) {
	h := newTestHandler(&stubProvider{}, "https://search.example.com")

	req := httptest.NewRequest(http.MethodGet, "/opensearch.xml", nil)
	req.Host = "internal:8080"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200", rec.Code)
	}
	ct := rec.Header().Get("Content-Type")
	if ct != "application/opensearchdescription+xml; charset=utf-8" {
		t.Fatalf("Content-Type %q", ct)
	}

	body := rec.Body.String()
	var doc openSearchDescription
	if err := xml.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
		t.Fatalf("xml unmarshal: %v\n%s", err, body)
	}
	if doc.ShortName != "Search" {
		t.Errorf("ShortName = %q", doc.ShortName)
	}
	if len(doc.URLs) == 0 {
		t.Fatal("expected Url templates")
	}
	foundHTML := false
	for _, u := range doc.URLs {
		if u.Type == "text/html" {
			foundHTML = true
			if u.Template != "https://search.example.com/?q={searchTerms}" {
				t.Errorf("html template = %q", u.Template)
			}
		}
	}
	if !foundHTML {
		t.Fatal("missing text/html Url template")
	}
}

func TestOpenSearchXMLUsesForwardedHeaders(t *testing.T) {
	h := newTestHandler(&stubProvider{}, "")

	req := httptest.NewRequest(http.MethodGet, "/opensearch.xml", nil)
	req.Host = "127.0.0.1:8080"
	req.Header.Set("X-Forwarded-Proto", "https")
	req.Header.Set("X-Forwarded-Host", "search.example.com")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if !strings.Contains(rec.Body.String(), `template="https://search.example.com/?q={searchTerms}"`) {
		t.Fatalf("forwarded origin missing from OpenSearch XML:\n%s", rec.Body.String())
	}
}

func TestOpenSearchXMLFallsBackToHost(t *testing.T) {
	h := newTestHandler(&stubProvider{}, "")

	req := httptest.NewRequest(http.MethodGet, "/opensearch.xml", nil)
	req.Host = "search.example.com"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if !strings.Contains(rec.Body.String(), `template="http://search.example.com/?q={searchTerms}"`) {
		t.Fatalf("Host fallback missing from OpenSearch XML:\n%s", rec.Body.String())
	}
}

func TestUnknownPathIsNotFound(t *testing.T) {
	h := newTestHandler(&stubProvider{}, "")
	req := httptest.NewRequest(http.MethodGet, "/nope", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status %d, want 404", rec.Code)
	}
}

func TestPluggableProviderInterface(t *testing.T) {
	var p search.Provider = &stubProvider{results: []search.Result{{
		Title:   "Custom Backend Hit",
		URL:     "https://example.com/custom",
		Snippet: "Returned by a plugged-in provider.",
	}}}
	h := New(Config{Provider: p, AppName: "Search"})

	req := httptest.NewRequest(http.MethodGet, "/search?q=custom", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	body, _ := io.ReadAll(rec.Body)
	if !strings.Contains(string(body), "Custom Backend Hit") {
		t.Fatal("handler did not use the injected Provider")
	}
}

func TestMemoryProviderEndToEnd(t *testing.T) {
	h := New(Config{
		Provider: search.NewMemoryProvider(search.SampleDocuments()),
		AppName:  "Search",
	})

	req := httptest.NewRequest(http.MethodGet, "/?q=healthz", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	body := rec.Body.String()
	if !strings.Contains(body, "Health Check Endpoint") {
		t.Fatalf("expected sample provider hit, body:\n%s", body)
	}
	if !strings.Contains(body, "https://example.com/docs/healthz") {
		t.Fatal("expected example.com sample URL")
	}
}

func TestSortedMetaIsStable(t *testing.T) {
	got := sortedMeta(map[string]string{"source": "sample", "kind": "docs"})
	if len(got) != 2 || got[0][0] != "kind" || got[1][0] != "source" {
		t.Fatalf("sortedMeta = %#v", got)
	}
}

func TestResultLinksAllowHTTPAndHTTPS(t *testing.T) {
	p := &stubProvider{results: []search.Result{
		{Title: "HTTP Result", URL: "http://example.com/docs/http"},
		{Title: "HTTPS Result", URL: "https://example.com/docs/https"},
	}}
	h := newTestHandler(p, "")

	req := httptest.NewRequest(http.MethodGet, "/?q=docs", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	body := rec.Body.String()
	if !strings.Contains(body, `<a href="http://example.com/docs/http" rel="noopener noreferrer">HTTP Result</a>`) {
		t.Fatalf("http result was not rendered as a clickable link:\n%s", body)
	}
	if !strings.Contains(body, `<a href="https://example.com/docs/https" rel="noopener noreferrer">HTTPS Result</a>`) {
		t.Fatalf("https result was not rendered as a clickable link:\n%s", body)
	}
	if strings.Contains(body, "#ZgotmplZ") {
		t.Fatal("http(s) links were rewritten to #ZgotmplZ")
	}
}

func TestMagnetResultLinkIsPreserved(t *testing.T) {
	magnet := "magnet:?xt=urn:btih:0123456789abcdef0123456789abcdef01234567&dn=Example+Item"
	p := &stubProvider{results: []search.Result{{
		Title: "Example Item",
		URL:   magnet,
	}}}
	h := newTestHandler(p, "")

	req := httptest.NewRequest(http.MethodGet, "/?q=item", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	body := rec.Body.String()
	if strings.Contains(body, "#ZgotmplZ") {
		t.Fatalf("magnet URL was rewritten to #ZgotmplZ:\n%s", body)
	}
	wantHref := `href="magnet:?xt=urn:btih:0123456789abcdef0123456789abcdef01234567&amp;dn=Example&#43;Item"`
	if !strings.Contains(body, wantHref) {
		t.Fatalf("magnet URL missing from href:\n%s", body)
	}
	if !strings.Contains(body, `<a href="magnet:`) {
		t.Fatal("magnet result was not rendered as a clickable link")
	}
}

func TestUnsafeResultURLsAreNeutralized(t *testing.T) {
	p := &stubProvider{results: []search.Result{
		{Title: "JS Hit", URL: `javascript:alert(1)`},
		{Title: "Data Hit", URL: `data:text/html,<script>alert(1)</script>`},
		{Title: "Breakout Hit", URL: `magnet:?xt=urn:btih:abc" onclick="alert(1)`},
		{Title: "Quoted Magnet", URL: `magnet:?xt=urn:btih:abc"onclick="alert(1)`},
	}}
	h := newTestHandler(p, "")

	req := httptest.NewRequest(http.MethodGet, "/?q=unsafe", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	body := rec.Body.String()
	if strings.Contains(body, `href="javascript:`) {
		t.Fatal("javascript: URL was rendered as a clickable href")
	}
	if strings.Contains(body, `href="data:`) {
		t.Fatal("data: URL was rendered as a clickable href")
	}
	if strings.Contains(body, `<script>alert(1)</script>`) {
		t.Fatal("data: payload was not escaped")
	}
	if strings.Contains(body, `onclick="alert(1)`) {
		t.Fatal("attribute breakout in magnet URL was not escaped")
	}
	if strings.Contains(body, `href="magnet:?xt=urn:btih:abc" onclick="alert(1)"`) {
		t.Fatal("raw quote in magnet URL broke out of the href attribute")
	}
	if strings.Contains(body, `href="magnet:?xt=urn:btih:abc"onclick="alert(1)"`) {
		t.Fatal("quoted magnet URL broke out of the href attribute")
	}
	if !strings.Contains(body, `href="magnet:?xt=urn:btih:abc%22onclick=%22alert%281%29"`) {
		t.Fatal("quoted magnet URL was not escaped in href")
	}
	if !strings.Contains(body, "<h2>JS Hit</h2>") {
		t.Fatal("javascript result title should render as non-clickable text")
	}
	if !strings.Contains(body, "<h2>Data Hit</h2>") {
		t.Fatal("data result title should render as non-clickable text")
	}
}
