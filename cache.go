// Copyright 2025 zampo.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// @contact  zampo3380@gmail.com

package cache

import (
	"sync"
	"time"

	"github.com/patrickmn/go-cache"
)

// LocalCache 本地缓存封装
type LocalCache struct {
	cache *cache.Cache
	mu    sync.RWMutex
	stats *Stats
}

// NewLocalCache 创建新的本地缓存
func NewLocalCache(opts *Options) *LocalCache {
	if opts == nil {
		opts = DefaultOptions()
	}

	c := cache.New(opts.DefaultExpiration, opts.CleanupInterval)

	lc := &LocalCache{
		cache: c,
		stats: &Stats{},
	}

	return lc
}

// Get 获取值
func (lc *LocalCache) Get(key string) (interface{}, bool) {
	value, found := lc.cache.Get(key)
	if lc.stats != nil {
		lc.mu.Lock()
		if found {
			lc.stats.Hits++
		} else {
			lc.stats.Misses++
		}
		lc.mu.Unlock()
	}
	return value, found
}

// Set 设置值
func (lc *LocalCache) Set(key string, value interface{}, expiration time.Duration) {
	lc.cache.Set(key, value, expiration)
	if lc.stats != nil {
		lc.mu.Lock()
		lc.stats.Sets++
		lc.mu.Unlock()
	}
}

// Delete 删除值
func (lc *LocalCache) Delete(key string) {
	lc.cache.Delete(key)
	if lc.stats != nil {
		lc.mu.Lock()
		lc.stats.Deletes++
		lc.mu.Unlock()
	}
}

// Clear 清空所有缓存
func (lc *LocalCache) Clear() {
	lc.cache.Flush()
	if lc.stats != nil {
		lc.mu.Lock()
		lc.stats = &Stats{}
		lc.mu.Unlock()
	}
}

// GetStats 获取统计信息
func (lc *LocalCache) GetStats() *Stats {
	lc.mu.RLock()
	defer lc.mu.RUnlock()

	stats := &Stats{
		Hits:    lc.stats.Hits,
		Misses:  lc.stats.Misses,
		Sets:    lc.stats.Sets,
		Deletes: lc.stats.Deletes,
		Items:   int64(lc.cache.ItemCount()),
	}
	return stats
}

// ItemCount 获取缓存项数量
func (lc *LocalCache) ItemCount() int {
	return lc.cache.ItemCount()
}
