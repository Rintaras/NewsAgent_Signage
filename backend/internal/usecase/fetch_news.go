package usecase

import (
	"context"
	"log"

	"github.com/newsagent/signage-backend/internal/domain"
	"github.com/newsagent/signage-backend/internal/infra/cache"
	"github.com/newsagent/signage-backend/internal/infra/llm"
	"github.com/newsagent/signage-backend/internal/infra/rss"
	"github.com/newsagent/signage-backend/internal/infra/scraper"
)

// FetchNewsUseCase はニュース取得→スクレイピング→要約→キャッシュのユースケース
type FetchNewsUseCase struct {
	fetcher    *rss.Fetcher
	scraper    *scraper.Scraper
	summarizer llm.Summarizer
	cache      *cache.ArticleCache
}

// NewFetchNewsUseCase は新しいFetchNewsUseCaseを生成
func NewFetchNewsUseCase(fetcher *rss.Fetcher, scraper *scraper.Scraper, summarizer llm.Summarizer, cache *cache.ArticleCache) *FetchNewsUseCase {
	return &FetchNewsUseCase{
		fetcher:    fetcher,
		scraper:    scraper,
		summarizer: summarizer,
		cache:      cache,
	}
}

// Execute はニュース取得→スクレイピング→構造化要約→キャッシュの一連の処理を実行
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

	// テストのため、処理を最大2件に制限（完了までの待ち時間を短縮）
	if len(articles) > 2 {
		articles = articles[:2]
		log.Printf("[UseCase] 処理対象を2件に制限します")
	}

	// 2. 各記事をスクレイピング→構造化要約（直列実行 - RPiリソース制約のため）
	summarized := make([]domain.Article, 0, len(articles))
	for i, article := range articles {
		log.Printf("[UseCase] 処理中 (%d/%d): %s", i+1, len(articles), article.Title)

		// 2a. 記事本文をスクレイピング
		content, err := uc.scraper.FetchContent(ctx, article.URL)
		if err != nil {
			log.Printf("[UseCase] スクレイピング失敗 (RSS要約を使用): %s - %v", article.Title, err)
			content = article.Summary // RSSの要約をフォールバック
		}
		article.FullContent = content

		// 2b. 構造化要約（起承転結）を生成
		structured, err := uc.summarizer.SummarizeStructured(ctx, article.Title, content)
		if err != nil {
			log.Printf("[UseCase] 構造化要約失敗: %s - %v", article.Title, err)
			// フォールバック: 短い要約を試行
			shortSummary, err2 := uc.summarizer.Summarize(ctx, article.Title, content)
			if err2 != nil {
				article.Summary = article.Title
				article.SummaryIntro = article.Title
			} else {
				article.Summary = shortSummary
				article.SummaryIntro = shortSummary
			}
		} else {
			article.SummaryIntro = structured.Intro
			article.SummaryBody = structured.Body
			article.SummaryTurn = structured.Turn
			article.SummaryConclusion = structured.Conclusion
			// 短い要約もIntroから生成
			article.Summary = structured.Intro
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
