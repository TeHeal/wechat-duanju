// Package redisx 提供 Redis 客户端与 key 命名。
// 规则：key 统一为 dj:<模块>:<用途>:<id>；除非明确需要永久保存，必须设置过期时间；
// 禁止 FLUSHDB、FLUSHALL、KEYS * 等影响整个库或阻塞服务的命令。
package redisx

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// Config 连接参数。与他人共用 Redis 时必须使用独立的 DB 编号（ADR 0003）。
type Config struct {
	Addr     string
	Password string
	DB       int
}

// Open 创建客户端并确认可连接。
func Open(ctx context.Context, cfg Config) (*redis.Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:                  cfg.Addr,
		Password:              cfg.Password,
		DB:                    cfg.DB,
		DialTimeout:           3 * time.Second,
		ReadTimeout:           2 * time.Second,
		WriteTimeout:          2 * time.Second,
		ContextTimeoutEnabled: true,
	})
	if err := rdb.Ping(ctx).Err(); err != nil {
		_ = rdb.Close()
		return nil, fmt.Errorf("redis: 连接 %s (db %d): %w", cfg.Addr, cfg.DB, err)
	}
	return rdb, nil
}

// Key 拼出 dj:<模块>:<用途>:<id>。
func Key(module, purpose string, ids ...string) string {
	return "dj:" + module + ":" + purpose + ":" + strings.Join(ids, ":")
}
