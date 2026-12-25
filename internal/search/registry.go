package search

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
)

const (
	// DefaultProvider is the built-in in-memory sample backend.
	DefaultProvider = "sample"
	// ProviderEnv is the environment variable that selects a registered provider.
	ProviderEnv = "SEARCH_PROVIDER"
)

// Config is passed to a Constructor when a provider is opened.
// Constructors may read process environment variables through Lookup.
type Config struct {
	// Values optionally overrides environment lookups. It is intended for tests
	// and explicit wiring; a nil map falls back to the process environment.
	Values map[string]string
}

// Lookup returns Values[key] when set, otherwise os.Getenv(key).
func (c Config) Lookup(key string) string {
	if c.Values != nil {
		if v, ok := c.Values[key]; ok {
			return v
		}
	}
	return os.Getenv(key)
}

// Constructor builds a Provider from Config.
type Constructor func(Config) (Provider, error)

// Registry holds named Provider constructors.
type Registry struct {
	mu           sync.RWMutex
	constructors map[string]Constructor
}

// NewRegistry returns an empty provider registry.
func NewRegistry() *Registry {
	return &Registry{constructors: make(map[string]Constructor)}
}

var defaultRegistry = NewRegistry()

func init() {
	MustRegister(DefaultProvider, newSampleProvider)
	MustRegister("memory", newSampleProvider)
}

func newSampleProvider(Config) (Provider, error) {
	return NewMemoryProvider(SampleDocuments()), nil
}

// Register adds a constructor to the default registry.
func Register(name string, constructor Constructor) error {
	return defaultRegistry.Register(name, constructor)
}

// MustRegister is like Register but panics on error. It is intended for init.
func MustRegister(name string, constructor Constructor) {
	if err := Register(name, constructor); err != nil {
		panic(err)
	}
}

// Open constructs the named provider from the default registry.
// An empty name selects DefaultProvider.
func Open(name string, cfg Config) (Provider, error) {
	return defaultRegistry.Open(name, cfg)
}

// OpenFromEnv opens the provider named by SEARCH_PROVIDER, defaulting to
// DefaultProvider when the variable is unset or blank.
func OpenFromEnv(cfg Config) (Provider, error) {
	name := strings.TrimSpace(cfg.Lookup(ProviderEnv))
	return Open(name, cfg)
}

// Names returns the registered provider names in sorted order.
func Names() []string {
	return defaultRegistry.Names()
}

// Register stores constructor under name.
func (r *Registry) Register(name string, constructor Constructor) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("search: provider name is empty")
	}
	if constructor == nil {
		return fmt.Errorf("search: provider %q has a nil constructor", name)
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.constructors[name]; exists {
		return fmt.Errorf("search: provider %q is already registered", name)
	}
	r.constructors[name] = constructor
	return nil
}

// Open constructs the named provider. An empty name selects DefaultProvider.
func (r *Registry) Open(name string, cfg Config) (Provider, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = DefaultProvider
	}

	r.mu.RLock()
	constructor, ok := r.constructors[name]
	r.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("search: unknown provider %q (registered: %s)", name, strings.Join(r.Names(), ", "))
	}

	provider, err := constructor(cfg)
	if err != nil {
		return nil, fmt.Errorf("search: open provider %q: %w", name, err)
	}
	if provider == nil {
		return nil, fmt.Errorf("search: provider %q returned nil", name)
	}
	return provider, nil
}

// Names returns the registered provider names in sorted order.
func (r *Registry) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]string, 0, len(r.constructors))
	for name := range r.constructors {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
