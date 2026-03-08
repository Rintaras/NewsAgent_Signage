package usecase

import (
	"context"
	"log"

	"github.com/newsagent/signage-backend/internal/domain"
	"github.com/newsagent/signage-backend/internal/infra/cache"
	"github.com/newsagent/signage-backend/internal/infra/llm"
	"github.com/newsagent/signage-backend/internal/infra/rss"
)

// FetchNewsUseCase はニュース取得→要約→キャッシュのユースケース
type FetchNewsUseCase struct {
	fetcher    *rss.Fetcher
	summarizer llm.Summarizer
	cache      *cache.ArticleCache
}

// NewFetchNewsUseCase は新しいFetchNewsUseCaseを生成
func NewFetchNewsUseCase(fetcher *rss.Fetcher, summarizer llm.Summarizer, cache *cache.ArticleCache) *FetchNewsUseCase {
	return &FetchNewsUseCase{
		fetcher:    fetcher,
		summarizer: summarizer,
		cache:      cache,
	}
}

// Execute はニュース取得→要約→キャッシュの一連の処理を実行
func (uc *FetchNewsUseCase) Execute(ctx context.Context) error {
	log.Println("[UseCase] ニュース取得を開始...")

	// 1. RSSフィード取得
	articles, err := uc.fetcher.FetchAll(ctx)
	if err != nil {
		return err
	}
	log.Printf("[UseCase] %d 件の記事を取得", len(articles))

	if len(articles) == 0 {
		log.Println("[UseCase] 新しい記事はありません")
		return nil
	}

	// 2. 各記事をLLMで要約（直列実行 - RPiリソース制約のため）
	summarized := make([]domain.Article, 0, len(articles))
	for i, article := range articles {
		log.Printf("[UseCase] 要約中 (%d/%d): %s", i+1, len(articles), article.Title)

		summary, err := uc.summarizer.Summarize(ctx, article.Title, article.Summary)
		if err != nil {
			log.Printf("[UseCase] 要約失敗 (スキップ): %s - %v", article.Title, err)
			// 要約失敗時はタイトルをそのまま使用
			article.Summary = article.Title
		} else {
			article.Summary = summary
		}
		summarized = append(summarized, article)
	}

	// 3. キャッシュに保存
	if err := uc.cache.SetArticles(ctx, summarized); err != nil {
		return err
	}
	log.Printf("[UseCase] %d 件の記事をキャッシュに保存", len(summarized))

	return nil
}
