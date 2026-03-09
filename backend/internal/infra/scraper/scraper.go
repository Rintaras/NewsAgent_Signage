package scraper

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// Scraper は記事URLからテキスト本文を抽出する
type Scraper struct {
	httpClient *http.Client
}

// NewScraper は新しいScraperを生成
func NewScraper() *Scraper {
	return &Scraper{
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

// contentSelectors は記事本文を含む可能性の高いセレクタ（優先度順）
var contentSelectors = []string{
	"article",
	"[role='main']",
	"main",
	".post-body",
	".article-body",
	".entry-content",
	".post-content",
	".article-content",
	".content",
	"#content",
	".markdown-body", // GitHub / Zenn
	".p-items_body",  // Qiita
	".it-MdContent",  // Qiita new
	"[itemprop='articleBody']",
}

// FetchContent は記事URLからテキスト本文を抽出する
func (s *Scraper) FetchContent(ctx context.Context, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("リクエスト生成エラー: %w", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; NewsAgent/1.0)")
	req.Header.Set("Accept", "text/html")
	req.Header.Set("Accept-Language", "ja,en;q=0.9")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("HTTP取得エラー: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTPステータスエラー: %d", resp.StatusCode)
	}

	// レスポンスサイズを制限（5MB）
	body := io.LimitReader(resp.Body, 5*1024*1024)

	doc, err := goquery.NewDocumentFromReader(body)
	if err != nil {
		return "", fmt.Errorf("HTML解析エラー: %w", err)
	}

	// スクリプト・スタイル・ナビゲーション要素を除去
	doc.Find("script, style, nav, header, footer, aside, .sidebar, .comments, .advertisement, noscript, iframe").Remove()

	// 本文抽出
	var content string
	for _, sel := range contentSelectors {
		selection := doc.Find(sel)
		if selection.Length() > 0 {
			content = extractText(selection.First())
			if len([]rune(content)) > 100 {
				break
			}
		}
	}

	// セレクタに一致しない場合は body 全体のテキスト
	if len([]rune(content)) < 100 {
		content = extractText(doc.Find("body"))
	}

	// テキストのクリーンアップ
	content = cleanText(content)

	// 3000文字に制限
	runes := []rune(content)
	if len(runes) > 3000 {
		content = string(runes[:3000])
	}

	if len([]rune(content)) < 50 {
		return "", fmt.Errorf("本文が短すぎます（%d文字）", len([]rune(content)))
	}

	log.Printf("[Scraper] %s から %d 文字を抽出", url, len([]rune(content)))
	return content, nil
}

// extractText はgoquery.Selectionからテキストを抽出する
func extractText(sel *goquery.Selection) string {
	var sb strings.Builder
	sel.Find("p, h1, h2, h3, h4, h5, h6, li, blockquote, pre, td, th").Each(func(i int, s *goquery.Selection) {
		text := strings.TrimSpace(s.Text())
		if text != "" {
			sb.WriteString(text)
			sb.WriteString("\n")
		}
	})
	result := sb.String()
	if result == "" {
		result = sel.Text()
	}
	return result
}

// cleanText はテキストから余分な空白・空行を取り除く
func cleanText(text string) string {
	lines := strings.Split(text, "\n")
	var cleaned []string
	prevEmpty := false
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			if !prevEmpty {
				cleaned = append(cleaned, "")
				prevEmpty = true
			}
			continue
		}
		prevEmpty = false
		cleaned = append(cleaned, line)
	}
	return strings.TrimSpace(strings.Join(cleaned, "\n"))
}
