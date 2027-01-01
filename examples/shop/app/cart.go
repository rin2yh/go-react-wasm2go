package app

import (
	"maps"
	"slices"
	"sync"
)

type cart struct {
	mu        sync.Mutex
	titles    []string
	listeners map[int]func()
	added     int
}

var shared = cart{listeners: map[int]func(){}}

func (c *cart) subscribe(onChange func()) func() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.added++
	id := c.added
	c.listeners[id] = onChange
	return func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		delete(c.listeners, id)
	}
}

func (c *cart) contents() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.titles
}

func (c *cart) add(title string) {
	c.mu.Lock()
	c.titles = append(slices.Clone(c.titles), title)
	listeners := slices.Collect(maps.Values(c.listeners))
	c.mu.Unlock()
	for _, tell := range listeners {
		tell()
	}
}
