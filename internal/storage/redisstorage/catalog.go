package redisstorage

import (
	"context"
	"encoding/json"
	"time"

	"github.com/Niptlox/stalcraft-auction/internal/models"
	"github.com/redis/go-redis/v9"
)

const catalogKey = "auction:catalog:v1"

type CatalogCache struct{ client *redis.Client }

func NewCatalogCache(client *redis.Client) *CatalogCache { return &CatalogCache{client: client} }

func (c *CatalogCache) Get(ctx context.Context) ([]models.Item, bool) {
	value, err := c.client.Get(ctx, catalogKey).Bytes()
	if err != nil {
		return nil, false
	}
	var items []models.Item
	if json.Unmarshal(value, &items) != nil {
		return nil, false
	}
	return items, true
}

func (c *CatalogCache) Set(ctx context.Context, items []models.Item) {
	value, err := json.Marshal(items)
	if err == nil {
		_ = c.client.Set(ctx, catalogKey, value, 60*time.Second).Err()
	}
}

func (c *CatalogCache) Invalidate(ctx context.Context) { _ = c.client.Del(ctx, catalogKey).Err() }
