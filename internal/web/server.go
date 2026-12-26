package web

import (
	"encoding/xml"
	"html/template"
	"log/slog"
	"net/http"
	"sort"
	"strings"

	"github.com/nexus-uw/generic-search-app/internal/search"
)

const defaultAppName = "Search"

// Config wires a Provider and optional public origin into the HTTP handler.
type Config struct {
	Provider  search.Provider
	PublicURL string
	AppName   string
	Logger    *slog.Logger
}

// Server serves the search UI, OpenSearch description, and health endpoint.
type Server struct {
	provider  search.Provider
	publicURL string
	appName   string
	log       *slog.Logger
	tmpl      *template.Template
}

type pageData struct {
	AppName     string
	Query       string
	Results     []search.Result
	Searched    bool
	Error       string
	ResultCount int
}

// New returns an http.Handler for the search application.
func New(cfg Config) http.Handler {
	s := newServer(cfg)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.handleSearch)
	mux.HandleFunc("GET /search", s.handleSearch)
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("HEAD /healthz", s.handleHealth)
	mux.HandleFunc("GET /opensearch.xml", s.handleOpenSearch)
	return mux
}

func newServer(cfg Config) *Server {
	name := strings.TrimSpace(cfg.AppName)
	if name == "" {
		name = defaultAppName
	}
	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}
	tmpl := template.Must(template.New("index").Funcs(template.FuncMap{
		"sortedMeta":  sortedMeta,
		"safeURL":     safeResultURL,
		"linkableURL": linkableResultURL,
	}).Parse(indexTemplate))
	return &Server{
		provider:  cfg.Provider,
		publicURL: cfg.PublicURL,
		appName:   name,
		log:       logger,
		tmpl:      tmpl,
	}
}

func sortedMeta(m map[string]string) [][2]string {
	if len(m) == 0 {
		return nil
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([][2]string, 0, len(keys))
	for _, k := range keys {
		out = append(out, [2]string{k, m[k]})
	}
	return out
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	data := pageData{
		AppName: s.appName,
		Query:   query,
	}

	if query != "" {
		data.Searched = true
		if s.provider == nil {
			data.Error = "Search is unavailable."
		} else {
			results, err := s.provider.Search(r.Context(), query)
			if err != nil {
				s.log.Error("search failed", "err", err)
				data.Error = "Search failed. Try again."
			} else {
				data.Results = results
				data.ResultCount = len(results)
			}
		}
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if err := s.tmpl.Execute(w, data); err != nil {
		s.log.Error("render failed", "err", err)
	}
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write([]byte("ok\n"))
	}
}

type openSearchDescription struct {
	XMLName        xml.Name        `xml:"OpenSearchDescription"`
	Xmlns          string          `xml:"xmlns,attr"`
	ShortName      string          `xml:"ShortName"`
	Description    string          `xml:"Description"`
	InputEncoding  string          `xml:"InputEncoding"`
	OutputEncoding string          `xml:"OutputEncoding"`
	URLs           []openSearchURL `xml:"Url"`
}

type openSearchURL struct {
	Type     string `xml:"type,attr"`
	Rel      string `xml:"rel,attr,omitempty"`
	Template string `xml:"template,attr"`
}

func (s *Server) handleOpenSearch(w http.ResponseWriter, r *http.Request) {
	base := BaseURL(r, s.publicURL)
	shortName := s.appName
	if len([]rune(shortName)) > 16 {
		shortName = string([]rune(shortName)[:16])
	}

	doc := openSearchDescription{
		Xmlns:          "http://a9.com/-/spec/opensearch/1.1/",
		ShortName:      shortName,
		Description:    "Generic " + s.appName,
		InputEncoding:  "UTF-8",
		OutputEncoding: "UTF-8",
		URLs: []openSearchURL{
			{
				Type:     "text/html",
				Template: base + "/?q={searchTerms}",
			},
			{
				Type:     "application/opensearchdescription+xml",
				Rel:      "self",
				Template: base + "/opensearch.xml",
			},
		},
	}

	w.Header().Set("Content-Type", "application/opensearchdescription+xml; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(xml.Header))
	enc := xml.NewEncoder(w)
	enc.Indent("", "  ")
	if err := enc.Encode(doc); err != nil {
		s.log.Error("opensearch encode failed", "err", err)
	}
}
