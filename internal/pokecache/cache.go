package pokecache

import (
	"fmt"
	"sync"
	"time"
)

type Cache struct {
	cache map[string]cacheEntry
	mu *sync.Mutex
}

type cacheEntry struct {
	createdAt  time.Time
	val []byte
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cache[key] = cacheEntry{
		createdAt: time.Now(),
		val: val,
	}
}
func (c *Cache) Display() {
	c.mu.Lock()
	defer c.mu.Unlock()

	for k , v := range c.cache {
		fmt.Print(k,": ",v)
	}
}
func (c *Cache) Get(key string) ([]byte,bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	entry , ok := c.cache[key]

	if !ok {
		return nil,false
	}

	return entry.val,true
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	done := make(chan bool)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <- done:
				return
			case t := <- ticker.C:
				c.mu.Lock()
				for key , value := range c.cache {
					if t.Sub(value.createdAt) > interval {
						delete(c.cache,key)
					}
				}
				c.mu.Unlock()
			}
		}
	}()
}


func NewCache(interval time.Duration) *Cache {
	c := &Cache{
		cache: make(map[string]cacheEntry),
		mu: &sync.Mutex{},
	}
	c.cache = make(map[string]cacheEntry)
	c.reapLoop(interval)
	return c
}