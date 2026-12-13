package internal

import (
	"fmt"
	"sort"
	"sync"

	"github.com/gogu-x/platform/store"
)

// Registry manages registered channel Provider implementations.
type Registry struct {
	mu        sync.RWMutex
	providers map[string]Provider
}

func NewRegistry() *Registry {
	r := &Registry{providers: make(map[string]Provider)}
	r.Register(NewDefaultProvider())
	r.Register(NewVXProvider())
	return r
}

func (r *Registry) Register(p Provider) {
	if p == nil {
		return
	}
	key := store.CanonicalChannelCode(p.Code())
	if key == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.providers[key] = p
}

// Codes returns a stable snapshot without exposing the registry map.
func (r *Registry) Codes() []string {
	r.mu.RLock()
	codes := make([]string, 0, len(r.providers))
	for code := range r.providers {
		codes = append(codes, code)
	}
	r.mu.RUnlock()
	sort.Strings(codes)
	return codes
}

// Resolve looks up the registered provider, using the default for empty requests.
func (r *Registry) Resolve(code string) (Provider, error) {
	key := store.NormalizeChannelCode(code)
	r.mu.RLock()
	p, ok := r.providers[key]
	r.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrUnsupportedChannel, key)
	}
	return p, nil
}

var defaultRegistry = NewRegistry()

func DefaultRegistry() *Registry { return defaultRegistry }
