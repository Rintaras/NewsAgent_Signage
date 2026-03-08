package scheduler

import (
	"context"
	"log"
	"time"

	"github.com/newsagent/signage-backend/internal/usecase"
)

// Scheduler は定期的にニュース取得を実行するスケジューラ
type Scheduler struct {
	useCase  *usecase.FetchNewsUseCase
	interval time.Duration
	maxRetry int
}

// NewScheduler は新しいSchedulerを生成
func NewScheduler(useCase *usecase.FetchNewsUseCase, interval time.Duration) *Scheduler {
	if interval == 0 {
		interval = 15 * time.Minute
	}
	return &Scheduler{
		useCase:  useCase,
		interval: interval,
		maxRetry: 3,
	}
}

// Start はスケジューラを開始（ブロッキング）
func (s *Scheduler) Start(ctx context.Context) {
	log.Printf("[Scheduler] 開始 (間隔: %v)", s.interval)

	// 起動直後に1回実行
	s.executeWithRetry(ctx)

	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("[Scheduler] 停止")
			return
		case <-ticker.C:
			s.executeWithRetry(ctx)
		}
	}
}

// executeWithRetry はリトライ付きでユースケースを実行
func (s *Scheduler) executeWithRetry(ctx context.Context) {
	for attempt := 1; attempt <= s.maxRetry; attempt++ {
		log.Printf("[Scheduler] ニュース取得実行 (試行 %d/%d)", attempt, s.maxRetry)

		if err := s.useCase.Execute(ctx); err != nil {
			log.Printf("[Scheduler] エラー (試行 %d/%d): %v", attempt, s.maxRetry, err)
			if attempt < s.maxRetry {
				time.Sleep(30 * time.Second)
				continue
			}
			log.Println("[Scheduler] 最大リトライ回数に到達。次のスケジュールまで待機。")
			return
		}

		log.Println("[Scheduler] ニュース取得完了")
		return
	}
}
