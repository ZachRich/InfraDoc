package cache

import (
    "context"
    "encoding/json"
    "fmt"
    "time"
    
    "github.com/go-redis/redis/v9"
    "github.com/sirupsen/logrus"
)

type RedisCache struct {
    client *redis.Client
    ctx    context.Context
}

func NewRedisCache(addr string, password string, db int) *RedisCache {
    client := redis.NewClient(&redis.Options{
        Addr:     addr,
        Password: password,
        DB:       db,
    })
    
    ctx := context.Background()
    
    if err := client.Ping(ctx).Err(); err != nil {
        logrus.Warnf("Redis connection failed: %v. Cache disabled.", err)
        return nil
    }
    
    return &RedisCache{
        client: client,
        ctx:    ctx,
    }
}

func (r *RedisCache) Set(key string, value interface{}, expiration time.Duration) error {
    if r == nil || r.client == nil {
        return nil
    }
    
    data, err := json.Marshal(value)
    if err != nil {
        return err
    }
    
    return r.client.Set(r.ctx, key, data, expiration).Err()
}

func (r *RedisCache) Get(key string, dest interface{}) error {
    if r == nil || r.client == nil {
        return fmt.Errorf("cache disabled")
    }
    
    data, err := r.client.Get(r.ctx, key).Result()
    if err != nil {
        return err
    }
    
    return json.Unmarshal([]byte(data), dest)
}

func (r *RedisCache) SetScanResult(scanID string, data interface{}) error {
    key := fmt.Sprintf("scan:%s", scanID)
    return r.Set(key, data, 1*time.Hour)
}

func (r *RedisCache) Close() error {
    if r == nil || r.client == nil {
        return nil
    }
    return r.client.Close()
}
