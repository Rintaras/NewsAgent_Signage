package domain

import "time"

// Article はニュース記事のドメインモデル
type Article struct {
	ID                string    `json:"id"`
	Title             string    `json:"title"`
	Summary           string    `json:"summary"`
	SummaryIntro      string    `json:"summary_intro"`
	SummaryBody       string    `json:"summary_body"`
	SummaryTurn       string    `json:"summary_turn"`
	SummaryConclusion string    `json:"summary_conclusion"`
	FullContent       string    `json:"-"` // APIには返さない（サイズが大きいため）
	URL               string    `json:"url"`
	Source            string    `json:"source"`
	Category          string    `json:"category"`
	PublishedAt       time.Time `json:"published_at"`
	FetchedAt         time.Time `json:"fetched_at"`
}
