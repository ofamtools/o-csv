package values

import (
	"fmt"
	"sort"
	"sync"
)

type Named[T any] struct {
	mu    sync.RWMutex
	items map[string]T
}

func NewNamed[T any]() *Named[T] { return &Named[T]{items: make(map[string]T)} }
func (n *Named[T]) Register(name string, item T) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	if name == "" {
		return fmt.Errorf("empty instance name")
	}
	n.items[name] = item
	return nil
}
func (n *Named[T]) Get(name string) (T, bool) {
	n.mu.RLock()
	defer n.mu.RUnlock()
	v, ok := n.items[name]
	return v, ok
}
func (n *Named[T]) Remove(name string) bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	_, ok := n.items[name]
	delete(n.items, name)
	return ok
}
func (n *Named[T]) Keys() []string {
	n.mu.RLock()
	defer n.mu.RUnlock()
	out := make([]string, 0, len(n.items))
	for k := range n.items {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
