package cache

import (
	"log"
	"sync"
	"time"
)

// cacheItem menyimpan nilai dan metadata
type cacheItem struct {
	Value      interface{}
	Expiration time.Time
	Frequency  int
}

// CacheManager mengelola item cache
type CacheManager struct {
	items map[string]*cacheItem
	mu    sync.RWMutex
}

// Membuat instance baru dari CacheManager
func NewCacheManager() *CacheManager {
	c := &CacheManager{
		items: make(map[string]*cacheItem),
	}
	go c.autoCleanup(10 * time.Second) // jalankan auto cleanup tiap 10 detik
	return c
}

// Menyimpan item ke cache
func (c *CacheManager) Set(key string, value interface{}, duration time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[key] = &cacheItem{
		Value:      value,
		Expiration: time.Now().Add(duration),
		Frequency:  0,
	}
	log.Printf("💾 Cached [%s] for %.0f seconds\n", key, duration.Seconds())
}

// Mengambil item dari cache (dengan TTL adaptif)
func (c *CacheManager) Get(key string) (interface{}, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	item, found := c.items[key]
	if !found {
		log.Printf("❌ Cache miss for [%s]", key)
		return nil, false
	}

	if time.Now().After(item.Expiration) {
		log.Printf("⌛ Cache expired for [%s]", key)
		delete(c.items, key)
		return nil, false
	}

	// Tambah frekuensi akses
	item.Frequency++

	// 🔁 Dynamic TTL logic
	baseTTL := 1 * time.Minute
	extension := time.Duration(item.Frequency) * 10 * time.Second
	if extension > 2*baseTTL {
		extension = 2 * baseTTL // batasi maksimal 3 menit
	}
	item.Expiration = time.Now().Add(baseTTL + extension)

	log.Printf("⚡ Cache hit [%s] → freq:%d, TTL extended to %.0fs", key, item.Frequency, (baseTTL + extension).Seconds())
	return item.Value, true
}

// Menghapus item tertentu
func (c *CacheManager) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.items, key)
	log.Printf("🗑️ Deleted cache [%s]", key)
}

// Menghapus semua cache
func (c *CacheManager) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items = make(map[string]*cacheItem)
	log.Println("🧹 Cleared all cache")
}

// Statistik cache
func (c *CacheManager) Stats() map[string]interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()

	stats := make(map[string]interface{})
	for key, item := range c.items {
		stats[key] = map[string]interface{}{
			"frequency":  item.Frequency,
			"expires_in": time.Until(item.Expiration).Seconds(),
		}
	}
	return stats
}

// 🧠 Fungsi pembersihan otomatis adaptif
func (c *CacheManager) autoCleanup(baseInterval time.Duration) {
	for {
		time.Sleep(baseInterval)

		c.mu.Lock()
		now := time.Now()
		removed := 0
		activeCount := len(c.items)
		totalFreq := 0

		for key, item := range c.items {
			if now.After(item.Expiration) {
				delete(c.items, key)
				removed++
			} else {
				totalFreq += item.Frequency
			}
		}
		c.mu.Unlock()

		if removed > 0 {
			log.Printf("🧹 Adaptive cleanup: removed %d expired items", removed)
		}

		// Adaptasi interval berdasarkan beban cache
		var nextInterval time.Duration
		switch {
		case activeCount == 0:
			nextInterval = 15 * time.Second
		case activeCount < 5:
			nextInterval = 10 * time.Second
		case activeCount < 20:
			nextInterval = 6 * time.Second
		default:
			nextInterval = 3 * time.Second
		}

		// Percepat jika rata-rata frekuensi tinggi
		avgFreq := 0
		if activeCount > 0 {
			avgFreq = totalFreq / activeCount
		}
		if avgFreq > 5 {
			nextInterval /= 2
		}

		log.Printf("⏱️ Next cleanup in %.1f seconds (items:%d, avgFreq:%d)", nextInterval.Seconds(), activeCount, avgFreq)
		baseInterval = nextInterval
	}
}
