package handlers

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage"
	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage/repo"
)

// CacheEntry represents an item in the in-memory cache.
type CacheEntry struct {
	Value     interface{} `json:"value"`
	CreatedAt time.Time   `json:"created_at"`
	ExpiresAt time.Time   `json:"expires_at"`
}

// SemanticCache is a thread-safe in-memory cache with SHA-256 hash matching and TTL eviction.
type SemanticCache struct {
	mu          sync.RWMutex
	entries     map[string]CacheEntry
	ttl         time.Duration
	cacheRepo   *repo.CacheEntryRecordRepo
}

// NewSemanticCache creates a new in-memory semantic cache.
func NewSemanticCache(ttl time.Duration, cacheRepo *repo.CacheEntryRecordRepo) *SemanticCache {
	return &SemanticCache{
		entries:   make(map[string]CacheEntry),
		ttl:       ttl,
		cacheRepo: cacheRepo,
	}
}

// Store adds an entry to the cache.
func (c *SemanticCache) Store(key string, value interface{}, ttl time.Duration) {
	expiresAt := time.Now().Add(ttl)
	entry := CacheEntry{
		Value:     value,
		CreatedAt: time.Now(),
		ExpiresAt: expiresAt,
	}

	c.mu.Lock()
	c.entries[key] = entry
	c.mu.Unlock()

	// Persist to repo if available
	if c.cacheRepo != nil {
		hashBytes := sha256.Sum256([]byte(key))
		jsonBytes, _ := json.Marshal(value)
		cacheRecord := storage.CacheEntryRecord{
			Key:       key,
			PromptHash: fmt.Sprintf("%x", hashBytes[:8]),
			Response:  string(jsonBytes),
			TTLSeconds: int(ttl.Seconds()),
			ExpiredAt: expiresAt,
		}
		_ = c.cacheRepo.Create(&cacheRecord)
	}
}

// Retrieve gets an entry from the cache.
func (c *SemanticCache) Retrieve(key string) (interface{}, bool) {
	c.mu.RLock()
	entry, exists := c.entries[key]
	c.mu.RUnlock()

	if !exists {
		return nil, false
	}

	if time.Now().After(entry.ExpiresAt) {
		// Expired, remove it
		c.mu.Lock()
		delete(c.entries, key)
		c.mu.Unlock()
		return nil, false
	}

	// Update repo hit count if available
	if c.cacheRepo != nil {
		record, err := c.cacheRepo.GetByKey(key)
		if err == nil {
			record.HitCount++
			_ = c.cacheRepo.Update(record)
		}
	}

	return entry.Value, true
}

// Stats returns cache statistics.
func (c *SemanticCache) Stats() (int, int) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	now := time.Now()
	active := 0
	expired := 0
	for _, entry := range c.entries {
		if now.After(entry.ExpiresAt) {
			expired++
		} else {
			active++
		}
	}
	return active, expired
}

// EvictExpired removes all expired entries.
func (c *SemanticCache) EvictExpired() int {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	count := 0
	for key, entry := range c.entries {
		if now.After(entry.ExpiresAt) {
			delete(c.entries, key)
			count++
		}
	}
	return count
}

// CacheService aggregates cache operations.
type CacheService struct {
	Cache *SemanticCache
}

// HandleCacheStore stores a response in the semantic cache.
func HandleCacheStore(svc *CacheService) func(c *gin.Context) {
	return func(c *gin.Context) {
		var req struct {
			Key     string      `json:"key" binding:"required"`
			Value   interface{} `json:"value" binding:"required"`
			TTL     int         `json:"ttl_seconds"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "key and value are required", "code": 400})
			return
		}

		ttl := svc.Cache.ttl
		if req.TTL > 0 {
			ttl = time.Duration(req.TTL) * time.Second
		}

		svc.Cache.Store(req.Key, req.Value, ttl)

		c.JSON(http.StatusOK, gin.H{
			"data": gin.H{
				"key":    req.Key,
				"stored": true,
				"ttl":    int(ttl.Seconds()),
			},
		})
	}
}

// HandleCacheRetrieve retrieves a response from the semantic cache.
func HandleCacheRetrieve(svc *CacheService) func(c *gin.Context) {
	return func(c *gin.Context) {
		var req struct {
			Key string `json:"key" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "key is required", "code": 400})
			return
		}

		value, found := svc.Cache.Retrieve(req.Key)

		c.JSON(http.StatusOK, gin.H{
			"data": gin.H{
				"key":   req.Key,
				"hit":   found,
				"value": value,
			},
		})
	}
}

// HandleCacheStats returns semantic cache statistics.
func HandleCacheStats(svc *CacheService) func(c *gin.Context) {
	return func(c *gin.Context) {
		active, expired := svc.Cache.Stats()

		// Evict expired entries
		evicted := svc.Cache.EvictExpired()

		c.JSON(http.StatusOK, gin.H{
			"data": gin.H{
				"active_entries":  active,
				"expired_entries": expired,
				"evicted":         evicted,
				"ttl_seconds":     int(svc.Cache.ttl.Seconds()),
			},
		})
	}
}
