package store

import (
	"container/list"
	"fmt"
	"log"
	"sync"
	"time"
)

type Entry struct {
	value string
	expiresAt time.Time
	element *list.Element
}

type LRUCache struct {
	mu sync.RWMutex
	capacity int
	items map[string]*Entry
	order *list.List // Front = Most Recently Used, Back = Least Recently Used
	persist *Persistence
}

func NewLRUCache(capacity int, persist *Persistence) *LRUCache {
	return &LRUCache{
		capacity: capacity,
		items: make(map[string]*Entry, capacity),
		order: list.New(),
		persist: persist,
	}
}

func (c *LRUCache) Get(key string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	// check if the key exists in the cache
	entry, exists := c.items[key]
	if !exists {
		// c.order.MoveToFront(elem)
		// return elem.Value.(*entry).value, true
		return "", false
	}

	// check if the item has expired or not
	if !entry.expiresAt.IsZero() && time.Now().After(entry.expiresAt) {
		// entry is expired in the cache and remove it from order list and map
		c.order.Remove(entry.element)
		delete(c.items, key)
		return "", false
	}

	// move the item to front in order list and mark it recently used
	c.order.MoveToFront(entry.element)

	// return the value of entry value along with a true flag indicating success
	return entry.value, true
}

func (c *LRUCache) Set(key string, value string, ttl time.Duration, replaying bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// check the expiry
	var expiresAt time.Time
	if ttl != 0 {
		expiresAt = time.Now().Add(ttl)
	}

	// check if key already exists if yes update else make a new entry
	if entry, exists := c.items[key]; exists {
		entry.value = value
		entry.expiresAt = expiresAt

		// mark it most recently used
		c.order.MoveToFront(entry.element)
	} else {
		element := c.order.PushFront(key)
		c.items[key] = &Entry{
			value: value,
			expiresAt: expiresAt,
			element: element,
		}
	}

	// evict the lease recently used item if the cache exceeds the capacity
	if c.order.Len() > c.capacity {
		oldest := c.order.Back()
		if oldest != nil {
			c.order.Remove(oldest)
			delete(c.items, oldest.Value.(string))
		}
	}

	// Persist the command in AOF if the persistence is enabled and not replaying
	// Format: SET key value
	// e.g., "SET one 1"
	if c.persist != nil && !replaying {
		cmd := fmt.Sprintf("SET %s %s", key, value)
		err := c.persist.Append(cmd)
		if err != nil {
			log.Println("Failed to store entry in Persistence store", err)
		}
	}
}

func (c *LRUCache) ActiveCacheExpiration() {
	// set the cleanup interval
	ticker := time.NewTicker(2 * time.Minute)
	defer ticker.Stop()

	// The channel on which the ticks are delivered.
	for range ticker.C {
		log.Panicln("ACTIVE Expiration - Running cache cleanup")
		
	}
}

func (c *LRUCache) cleanupExpiredItems() {
	c.mu.Lock()
	defer c.mu.Unlock()

	// iterate the lru cache double LL order from back to front - old -> new
	for e := c.order.Back(); e != nil; e = e.Prev() {
		item := c.items[e.Value.(string)]

		// Skip the item if it does not have expiry time
		if item.expiresAt.IsZero() {
			continue
		}

		// Remove the expired item from map and cache list
		if time.Now().After(item.expiresAt) {
			c.order.Remove(e)
			delete(c.items, e.Value.(string))
			log.Printf("Removed expired item: %s\n", e.Value)
		}
	}

	// If the cache exceeds the capacity evict Least Recently used item from cache and map
	if c.order.Len() > c.capacity {
		oldest := c.order.Back()
		c.order.Remove(oldest)
		delete(c.items, oldest.Value.(string))
	}
}