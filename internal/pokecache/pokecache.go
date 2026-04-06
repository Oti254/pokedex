package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	caches map[string]cacheEntry
	mux *sync.Mutex

}

type cacheEntry struct {
	createdAt time.Time
	val []byte
}

/**
*
* NewCache - creates a new cache with a configurable interval
* @interval: time passed for the reaping of the old cache entries
*
* Return: *Cache - pointer to the cache struct
*
*/
func NewCache(interval time.Duration) Cache{
	c := Cache {
		caches: make(map[string]cacheEntry),
		mux: &sync.Mutex{},
	}

	go c.reapLoop(interval)

	return c
}

/**
* 
* cacheAdd - adds a new entry to the cache
* @key: the key value of the map
* @val: a slice of bytes containing the values
*
* Return: nothing
*
*/
func (c *Cache) Add(key string, val []byte) {
	currentTime := time.Now()

	newEntry := cacheEntry {
		createdAt: currentTime,
		val: val,
	}

	c.mux.Lock()
	defer c.mux.Unlock()
	c.caches[key] = newEntry
}

/** 
*
* Get - checks if an entry is in the cache
* @key: the entry to be checked
*
* Return: []byte, bool
*
*/

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mux.Lock()
	defer c.mux.Unlock()
	item, exists := c.caches[key]
	if !exists {
		return nil, false
	}
	
	return item.val, true
}

/**
*
* reapLoop - deletes a cache entry if it lasts more than a set interval
* @interval: amount of time the cache lasts
*
* Return: Nothing
*
*/
func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	for range ticker.C {
		c.mux.Lock()
		for key, value := range c.caches {
			if time.Since(value.createdAt) > interval {
				delete(c.caches, key)
			}
		}
		c.mux.Unlock()
	}
}
