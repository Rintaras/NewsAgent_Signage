package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/newsagent/signage-backend/internal/domain"
	"github.com/redis/go-redis/v9"
)

const (
	articlesKey = "news:articles"
	defaultTTL  = 6 * time.Hour
)

// ArticleCache はRedisベースのキャッシュ
type ArticleCache struct {
	client *redis.Client
	ttl    time.Duration
}

// NewArticleCache は新しいArticleCacheを生成
func NewArticleCache(addr, password string, db int) *ArticleCache {
	if addr == "" {
		addr = "redis:6379"
	}
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})
	return &ArticleCache{
		client: client,
		ttl:    defaultTTL,
	}
}

// GetArticles はキャッシュから記事一覧を取得
func (c *ArticleCache) GetArticles(ctx context.Context) ([]domain.Article, error) {
	data, err := c.client.Get(ctx, articlesKey).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("Redis GET エラー: %w", err)
	}

	var articles []domain.Article
	if err := json.Unmarshal(data, &articles); err != nil {
		return nil, fmt.Errorf("JSON Unmarshal エラー: %w", err)
	}

	return articles, nil
}

// SetArticles は記事一覧をキャッシュに保存
func (c *ArticleCache) SetArticles(ctx context.Context, articles []domain.Article) error {
	data, err := json.Marshal(articles)
	if err != nil {
		return fmt.Errorf("JSON Marshal エラー: %w", err)
	}

	if err := c.client.Set(ctx, articlesKey, data, c.ttl).Err(); err != nil {
		return fmt.Errorf("Redis SET エラー: %w", err)
	}

	return nil
}

// Ping はRedis接続を確認
func (c *ArticleCache) Ping(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}

// Close はRedisクライアントを閉じる
func (c *ArticleCache) Close() error {
	return c.client.Close()
}
