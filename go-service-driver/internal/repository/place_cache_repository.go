package repository

import (
	"context"
	"encoding/json"
	"time"

	"github.com/go-redis/redis/v8"
)

// PlaceCacheEntry 是 place 搜索结果在 Redis 中的信封。
// Empty=true 表示"已知空结果"(缓存穿透防护标记),用来和两种情况区分开:
//   - 真正的缓存 miss(Redis 中根本没有这个 key)
//   - 缓存的真实数据(Empty=false 且 Payload 非空)
//
// Payload 用 json.RawMessage 保持不透明,避免 repository 依赖 dto 层。
type PlaceCacheEntry struct {
	Empty   bool            `json:"empty"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

type placeCacheRepository struct {
	rdb *redis.Client
}

func NewPlaceCacheRepository(rdb *redis.Client) PlaceCacheRepository {
	return &placeCacheRepository{rdb: rdb}
}

// Get 返回缓存信封;缓存 miss(key 不存在)时返回 (nil, nil),不视为错误。
func (r *placeCacheRepository) Get(ctx context.Context, key string) (*PlaceCacheEntry, error) {
	val, err := r.rdb.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // 缓存 miss
		}
		return nil, err
	}

	var entry PlaceCacheEntry
	if err := json.Unmarshal(val, &entry); err != nil {
		return nil, err
	}
	return &entry, nil
}

// Set 以给定 TTL 写入缓存信封。TTL 的抖动由调用方(service)决定,repository 只负责存。
func (r *placeCacheRepository) Set(ctx context.Context, key string, entry *PlaceCacheEntry, ttl time.Duration) error {
	data, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	return r.rdb.Set(ctx, key, data, ttl).Err()
}
