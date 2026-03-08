package rss

import (
	"context"
	"crypto/sha256"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/mmcdole/gofeed"
	"github.com/newsagent/signage-backend/internal/domain"
)

// FeedSource はRSSフィードソースの定義
type FeedSource struct {
	Name string
	URL  string
}

// DefaultSources はデフォルトのフィードソース一覧
var DefaultSources = []FeedSource{
	{Name: "hackernews", URL: "https://hnrss.org/frontpage?count=10"},
	{Name: "zenn", URL: "https://zenn.dev/feed"},
	{Name: "qiita", URL: "https://qiita.com/popular-items/feed"},
}

// Fetcher はRSSフィードを取得するインフラ層
type Fetcher struct {
	parser  *gofeed.Parser
	sources []FeedSource
	timeout time.Duration
}

// NewFetcher は新しいFetcherを生成
func NewFetcher(sources []FeedSource, timeout time.Duration) *Fetcher {
	if sources == nil {
		sources = DefaultSources
	}
	if timeout == 0 {
		timeout = 15 * time.Second
	}
	return &Fetcher{
		parser:  gofeed.NewParser(),
		sources: sources,
		timeout: timeout,
	}
}

// FetchAll は全ソースからRSSフィードを取得して記事リストを返す
func (f *Fetcher) FetchAll(ctx context.Context) ([]domain.Article, error) {
	var (
		mu       sync.Mutex
		articles []domain.Article
		wg       sync.WaitGroup
	)

	for _, src := range f.sources {
		wg.Add(1)
		go func(source FeedSource) {
			defer wg.Done()

			fetchCtx, cancel := context.WithTimeout(ctx, f.timeout)
			defer cancel()

			items, err := f.fetchSource(fetchCtx, source)
			if err != nil {
				log.Printf("[RSS] %s の取得に失敗: %v", source.Name, err)
				return
			}

			mu.Lock()
			articles = append(articles, items...)
			mu.Unlock()

			log.Printf("[RSS] %s から %d 件取得", source.Name, len(items))
		}(src)
	}

	wg.Wait()
	return articles, nil
}

// fetchSource は1つのソースからフィードを取得
func (f *Fetcher) fetchSource(ctx context.Context, source FeedSource) ([]domain.Article, error) {
	feed, err := f.parser.ParseURLWithContext(source.URL, ctx)
	if err != nil {
		return nil, fmt.Errorf("RSS解析エラー (%s): %w", source.Name, err)
	}

	maxItems := 10
	if len(feed.Items) < maxItems {
		maxItems = len(feed.Items)
	}

	articles := make([]domain.Article, 0, maxItems)
	now := time.Now()

	for _, item := range feed.Items[:maxItems] {
		publishedAt := now
		if item.PublishedParsed != nil {
			publishedAt = *item.PublishedParsed
		}

		content := item.Description
		if item.Content != "" {
			content = item.Content
		}

		// タイトル+URLからIDを生成
		id := generateID(source.Name, item.Link)

		articles = append(articles, domain.Article{
			ID:          id,
			Title:       item.Title,
			Summary:     truncateContent(content, 500),
			URL:         item.Link,
			Source:      source.Name,
			PublishedAt: publishedAt,
			FetchedAt:   now,
		})
	}

	return articles, nil
}

// generateID はソース名とURLからユニークIDを生成
func generateID(source, url string) string {
	h := sha256.Sum256([]byte(source + ":" + url))
	return fmt.Sprintf("%x", h[:8])
}

// truncateContent はコンテンツを指定文字数で切り詰める
func truncateContent(content string, maxLen int) string {
	runes := []rune(content)
	if len(runes) <= maxLen {
		return content
	}
	return string(runes[:maxLen]) + "..."
}
