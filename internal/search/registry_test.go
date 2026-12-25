package search

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestDefaultRegistryHasSampleProvider(t *testing.T) {
	names := Names()
	if !containsName(names, DefaultProvider) {
		t.Fatalf("Names() = %v, want %q", names, DefaultProvider)
	}

	p, err := Open("", Config{})
	if err != nil {
		t.Fatalf("Open default: %v", err)
	}
	results, err := p.Search(context.Background(), "docs")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(results) == 0 {
		t.Fatal("default sample provider returned no results for docs")
	}
}

func TestOpenKnownProvider(t *testing.T) {
	p, err := Open("sample", Config{})
	if err != nil {
		t.Fatalf("Open(sample): %v", err)
	}
	if p == nil {
		t.Fatal("expected provider")
	}

	alias, err := Open("memory", Config{})
	if err != nil {
		t.Fatalf("Open(memory): %v", err)
	}
	if alias == nil {
		t.Fatal("expected memory alias provider")
	}
}

func TestOpenUnknownProviderListsRegistered(t *testing.T) {
	_, err := Open("missing-backend", Config{})
	if err == nil {
		t.Fatal("expected error for unknown provider")
	}
	msg := err.Error()
	if !strings.Contains(msg, `unknown provider "missing-backend"`) {
		t.Fatalf("error %q missing unknown provider name", msg)
	}
	for _, name := range Names() {
		if !strings.Contains(msg, name) {
			t.Fatalf("error %q does not list registered provider %q", msg, name)
		}
	}
}

func TestOpenFromEnvDefaultsAndSelects(t *testing.T) {
	p, err := OpenFromEnv(Config{Values: map[string]string{ProviderEnv: ""}})
	if err != nil {
		t.Fatalf("OpenFromEnv default: %v", err)
	}
	if p == nil {
		t.Fatal("expected default provider")
	}

	p, err = OpenFromEnv(Config{Values: map[string]string{ProviderEnv: "  sample  "}})
	if err != nil {
		t.Fatalf("OpenFromEnv sample: %v", err)
	}
	if p == nil {
		t.Fatal("expected sample provider")
	}

	_, err = OpenFromEnv(Config{Values: map[string]string{ProviderEnv: "not-registered"}})
	if err == nil {
		t.Fatal("expected unknown provider error")
	}
	if !strings.Contains(err.Error(), "not-registered") {
		t.Fatalf("error %q", err)
	}
}

func TestRegistryNamesAreSorted(t *testing.T) {
	r := NewRegistry()
	mustRegister(t, r, "zeta", stubConstructor)
	mustRegister(t, r, "alpha", stubConstructor)

	got := r.Names()
	if len(got) != 2 || got[0] != "alpha" || got[1] != "zeta" {
		t.Fatalf("Names() = %v, want [alpha zeta]", got)
	}
}

func TestRegistryDuplicateAndInvalidRegistration(t *testing.T) {
	r := NewRegistry()
	if err := r.Register("sample", stubConstructor); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if err := r.Register("sample", stubConstructor); err == nil {
		t.Fatal("expected duplicate registration error")
	} else if !strings.Contains(err.Error(), "already registered") {
		t.Fatalf("duplicate error = %q", err)
	}

	if err := r.Register("", stubConstructor); err == nil {
		t.Fatal("expected empty name error")
	}
	if err := r.Register("   ", stubConstructor); err == nil {
		t.Fatal("expected blank name error")
	}
	if err := r.Register("nilctor", nil); err == nil {
		t.Fatal("expected nil constructor error")
	}
}

func TestRegistryOpenUsesConstructorConfig(t *testing.T) {
	r := NewRegistry()
	mustRegister(t, r, "echo", func(cfg Config) (Provider, error) {
		return echoProvider{prefix: cfg.Lookup("ECHO_PREFIX")}, nil
	})

	p, err := r.Open("echo", Config{Values: map[string]string{"ECHO_PREFIX": "hit:"}})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	results, err := p.Search(context.Background(), "docs")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(results) != 1 || results[0].Title != "hit:docs" {
		t.Fatalf("results = %+v", results)
	}
}

func TestRegistryConstructorErrorAndNilProvider(t *testing.T) {
	r := NewRegistry()
	mustRegister(t, r, "boom", func(Config) (Provider, error) {
		return nil, errors.New("nope")
	})
	mustRegister(t, r, "nilprov", func(Config) (Provider, error) {
		return nil, nil
	})

	if _, err := r.Open("boom", Config{}); err == nil || !strings.Contains(err.Error(), "nope") {
		t.Fatalf("boom error = %v", err)
	}
	if _, err := r.Open("nilprov", Config{}); err == nil || !strings.Contains(err.Error(), "returned nil") {
		t.Fatalf("nil provider error = %v", err)
	}
}

func stubConstructor(Config) (Provider, error) {
	return NewMemoryProvider(nil), nil
}

func mustRegister(t *testing.T, r *Registry, name string, constructor Constructor) {
	t.Helper()
	if err := r.Register(name, constructor); err != nil {
		t.Fatalf("Register(%q): %v", name, err)
	}
}

func containsName(names []string, want string) bool {
	for _, name := range names {
		if name == want {
			return true
		}
	}
	return false
}

type echoProvider struct {
	prefix string
}

func (p echoProvider) Search(_ context.Context, query string) ([]Result, error) {
	return []Result{{
		Title:   p.prefix + query,
		URL:     "https://example.com/echo",
		Snippet: query,
	}}, nil
}
