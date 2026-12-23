package calculator

import (
	"fmt"
	"sync"
)

type Registry struct {
	mu    sync.RWMutex
	items map[string]Calculator
}

func NewRegistry() *Registry {
	return &Registry{items: make(map[string]Calculator)}
}

func (r *Registry) Register(c Calculator) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[c.Slug()] = c
}

func (r *Registry) Get(slug string) (Calculator, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.items[slug]
	if !ok {
		return nil, fmt.Errorf("calculator %q is not registered", slug)
	}
	return c, nil
}
