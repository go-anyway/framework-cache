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
	"fmt"
	"time"

	pkgConfig "github.com/go-anyway/framework-config"
)

// Config 本地缓存配置结构体（用于从配置文件创建）
type Config struct {
	Enabled           bool               `yaml:"enabled" env:"CACHE_ENABLED" default:"true"`
	DefaultExpiration pkgConfig.Duration `yaml:"default_expiration" env:"CACHE_DEFAULT_EXPIRATION" default:"5m"`
	CleanupInterval   pkgConfig.Duration `yaml:"cleanup_interval" env:"CACHE_CLEANUP_INTERVAL" default:"10m"`
	EnableStats       bool               `yaml:"enable_stats" env:"CACHE_ENABLE_STATS" default:"true"`
}

// Validate 验证本地缓存配置
func (c *Config) Validate() error {
	if c == nil {
		return fmt.Errorf("cache config cannot be nil")
	}
	if !c.Enabled {
		return nil // 如果未启用，不需要验证
	}
	return nil
}

// ToOptions 转换为 Options
func (c *Config) ToOptions() (*Options, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if !c.Enabled {
		return nil, fmt.Errorf("cache is not enabled")
	}

	defaultExpiration := c.DefaultExpiration.Duration()
	if defaultExpiration == 0 {
		defaultExpiration = 5 * time.Minute
	}

	cleanupInterval := c.CleanupInterval.Duration()
	if cleanupInterval == 0 {
		cleanupInterval = 10 * time.Minute
	}

	return &Options{
		DefaultExpiration: defaultExpiration,
		CleanupInterval:   cleanupInterval,
		EnableStats:       c.EnableStats,
	}, nil
}

// Options 本地缓存配置选项（内部使用）
type Options struct {
	DefaultExpiration time.Duration // 默认过期时间
	CleanupInterval   time.Duration // 清理间隔
	EnableStats       bool          // 是否启用统计
}

// DefaultOptions 返回默认配置选项
func DefaultOptions() *Options {
	return &Options{
		DefaultExpiration: 5 * time.Minute,
		CleanupInterval:   10 * time.Minute,
		EnableStats:       true,
	}
}
