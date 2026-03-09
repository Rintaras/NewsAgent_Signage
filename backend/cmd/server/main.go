package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/newsagent/signage-backend/internal/handler"
	"github.com/newsagent/signage-backend/internal/infra/cache"
	"github.com/newsagent/signage-backend/internal/infra/llm"
	"github.com/newsagent/signage-backend/internal/infra/rss"
	"github.com/newsagent/signage-backend/internal/infra/scraper"
	"github.com/newsagent/signage-backend/internal/scheduler"
	"github.com/newsagent/signage-backend/internal/usecase"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Println("NewsAgent Signage Backend 起動中...")

	// 環境変数から設定を読み込み
	port := getEnv("PORT", "8080")
	redisAddr := getEnv("REDIS_ADDR", "localhost:6379")
	redisPassword := getEnv("REDIS_PASSWORD", "")
	ollamaURL := getEnv("OLLAMA_URL", "http://localhost:11434")
	ollamaModel := getEnv("OLLAMA_MODEL", "gemma:2b")
	fetchIntervalStr := getEnv("FETCH_INTERVAL", "15m")

	fetchInterval, err := time.ParseDuration(fetchIntervalStr)
	if err != nil {
		log.Printf("FETCH_INTERVAL の解析に失敗、デフォルト(15m)を使用: %v", err)
		fetchInterval = 15 * time.Minute
	}

	// インフラ層の初期化
	articleCache := cache.NewArticleCache(redisAddr, redisPassword, 0)
	defer articleCache.Close()

	rssFetcher := rss.NewFetcher(nil, 15*time.Second)
	ollamaClient := llm.NewOllamaClient(ollamaURL, ollamaModel)
	webScraper := scraper.NewScraper()

	// ユースケースの初期化
	fetchNewsUC := usecase.NewFetchNewsUseCase(rssFetcher, webScraper, ollamaClient, articleCache)

	// スケジューラの初期化
	sched := scheduler.NewScheduler(fetchNewsUC, fetchInterval)

	// HTTPハンドラの初期化
	apiHandler := handler.NewAPIHandler(articleCache)
	mux := http.NewServeMux()
	apiHandler.RegisterRoutes(mux)

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      handler.CORSMiddleware(mux),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	// コンテキスト（graceful shutdown用）
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// スケジューラをバックグラウンドで開始
	go sched.Start(ctx)

	// シグナルハンドラ
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigCh
		log.Println("シャットダウンシグナルを受信...")
		cancel()

		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownCancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("HTTPサーバーシャットダウンエラー: %v", err)
		}
	}()

	// HTTPサーバー起動
	log.Printf("HTTPサーバーを起動: :%s", port)
	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatalf("HTTPサーバーエラー: %v", err)
	}

	log.Println("サーバーが正常終了しました")
}

func getEnv(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}
