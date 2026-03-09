package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

// StructuredSummary は起承転結の構造化要約
type StructuredSummary struct {
	Intro      string `json:"intro"`
	Body       string `json:"body"`
	Turn       string `json:"turn"`
	Conclusion string `json:"conclusion"`
}

// Summarizer はLLMによるテキスト要約インターフェース
type Summarizer interface {
	Summarize(ctx context.Context, title, content string) (string, error)
	SummarizeStructured(ctx context.Context, title, content string) (*StructuredSummary, error)
}

// OllamaClient はOllama APIクライアント
type OllamaClient struct {
	baseURL    string
	model      string
	httpClient *http.Client
}

// ollamaRequest はOllama APIリクエスト
type ollamaRequest struct {
	Model   string                 `json:"model"`
	Prompt  string                 `json:"prompt"`
	Stream  bool                   `json:"stream"`
	Options map[string]interface{} `json:"options,omitempty"`
}

// ollamaResponse はOllama APIレスポンス
type ollamaResponse struct {
	Response string `json:"response"`
	Done     bool   `json:"done"`
}

// NewOllamaClient は新しいOllamaClientを生成
func NewOllamaClient(baseURL, model string) *OllamaClient {
	if baseURL == "" {
		baseURL = "http://ollama:11434"
	}
	if model == "" {
		model = "gemma:2b"
	}
	return &OllamaClient{
		baseURL: baseURL,
		model:   model,
		httpClient: &http.Client{
			Timeout: 180 * time.Second,
		},
	}
}

// Summarize は記事タイトルと内容から短い要約を生成
func (c *OllamaClient) Summarize(ctx context.Context, title, content string) (string, error) {
	if len([]rune(content)) < 30 {
		return content, nil
	}

	runes := []rune(content)
	if len(runes) > 500 {
		content = string(runes[:500])
	}

	prompt := fmt.Sprintf(`以下のIT関連記事を日本語で1〜2文（50文字以内）に要約してください。
専門用語はそのまま使ってください。要約のみを出力し、余計な前置きは不要です。

タイトル: %s
内容: %s

要約:`, title, content)

	return c.generate(ctx, prompt, 100)
}

// SummarizeStructured は記事の構造化要約（起承転結）を生成
// 小さいモデルでも安定出力できるよう、4回に分けてLLMを呼び出す
func (c *OllamaClient) SummarizeStructured(ctx context.Context, title, content string) (*StructuredSummary, error) {
	if len([]rune(content)) < 50 {
		return &StructuredSummary{
			Intro:      content,
			Body:       "",
			Turn:       "",
			Conclusion: "",
		}, nil
	}

	// 本文を1000文字に制限
	runes := []rune(content)
	if len(runes) > 1000 {
		content = string(runes[:1000])
	}

	type sectionDef struct {
		instruction string
		field       *string
	}

	summary := &StructuredSummary{}

	sections := []sectionDef{
		{
			instruction: "この記事の背景やテーマを2〜3文で簡潔に説明してください。",
			field:       &summary.Intro,
		},
		{
			instruction: "この記事の主な技術的ポイントや具体的な内容を2〜3文で説明してください。",
			field:       &summary.Body,
		},
		{
			instruction: "この記事で指摘されている課題、注意点、または意外な点を2〜3文で説明してください。",
			field:       &summary.Turn,
		},
		{
			instruction: "この記事のまとめや今後の展望を2〜3文で説明してください。",
			field:       &summary.Conclusion,
		},
	}

	var history string
	for _, sec := range sections {
		var prompt string
		if history == "" {
			prompt = fmt.Errorf(`以下のIT記事について、%s
箇条書きは使わず自然な文章で、日本語で80文字程度で書いてください。余計な前置きは不要です。

記事タイトル: %s
記事内容: %s

回答:`, sec.instruction, title, content).Error()
		} else {
			prompt = fmt.Errorf(`以下のIT記事について、%s
箇条書きは使わず自然な文章で、日本語で80文字程度で書いてください。余計な前置きは不要です。
【重要】以下の内容はすでに説明済みです。これらと内容が重複しないように、新しい情報や続きの視点のみを書いてください。
--- すでに説明済みの内容 ---
%s
-----------------------------

記事タイトル: %s
記事内容: %s

回答:`, sec.instruction, history, title, content).Error()
		}

		result, err := c.generate(ctx, prompt, 150)
		if err != nil {
			log.Printf("[LLM] セクション生成失敗: %v", err)
			*sec.field = ""
			continue
		}

		// 余計な前置きの除去
		result = cleanSummaryText(result)
		*sec.field = result

		// 履歴に追加
		history += fmt.Sprintf("- %s\n", result)
	}

	// summaryフィールドにはintroを設定
	summary.Intro = strings.TrimSpace(summary.Intro)
	if summary.Intro == "" {
		summary.Intro = title
	}

	return summary, nil
}

// cleanSummaryText は要約テキストから余計な書式を取り除く
func cleanSummaryText(text string) string {
	text = strings.TrimSpace(text)

	// 「回答:」「要約:」等の前置きを除去
	for _, prefix := range []string{"回答:", "回答：", "要約:", "要約："} {
		text = strings.TrimPrefix(text, prefix)
	}
	text = strings.TrimSpace(text)

	// マークダウンの太字記法 (**text**) を除去
	for strings.Contains(text, "**") {
		start := strings.Index(text, "**")
		end := strings.Index(text[start+2:], "**")
		if end == -1 {
			break
		}
		inner := text[start+2 : start+2+end]
		text = text[:start] + inner + text[start+2+end+2:]
	}

	// 箇条書きの記号を除去
	lines := strings.Split(text, "\n")
	var cleaned []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		// 「- 」「* 」「1. 」等を除去
		for _, p := range []string{"- ", "* ", "• "} {
			line = strings.TrimPrefix(line, p)
		}
		if len(line) > 2 && line[1] == '.' && line[0] >= '0' && line[0] <= '9' {
			line = strings.TrimSpace(line[2:])
		}
		cleaned = append(cleaned, line)
	}

	return strings.Join(cleaned, " ")
}

// generate はOllama APIを呼び出してテキスト生成する共通メソッド
func (c *OllamaClient) generate(ctx context.Context, prompt string, maxTokens int) (string, error) {
	req := ollamaRequest{
		Model:  c.model,
		Prompt: prompt,
		Stream: false,
		Options: map[string]interface{}{
			"temperature": 0.3,
			"num_predict": maxTokens,
			"top_p":       0.9,
		},
	}

	body, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("リクエストJSON生成エラー: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/generate", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("HTTPリクエスト生成エラー: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("Ollama API呼び出しエラー: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("Ollama APIエラー (status=%d): %s", resp.StatusCode, string(respBody))
	}

	var ollamaResp ollamaResponse
	if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
		return "", fmt.Errorf("レスポンスJSON解析エラー: %w", err)
	}

	result := strings.TrimSpace(ollamaResp.Response)
	if result == "" {
		return "", fmt.Errorf("空のレスポンス")
	}

	return result, nil
}

// parseStructuredSummary はマーカー（【導入】【展開】【転換】【結論】）で区切られたテキストを解析する
func parseStructuredSummary(text string) *StructuredSummary {
	summary := &StructuredSummary{}

	markers := []struct {
		marker string
		field  *string
	}{
		{"【導入】", &summary.Intro},
		{"【展開】", &summary.Body},
		{"【転換】", &summary.Turn},
		{"【結論】", &summary.Conclusion},
	}

	// 各マーカーの位置を検出
	for i, m := range markers {
		start := strings.Index(text, m.marker)
		if start == -1 {
			continue
		}
		contentStart := start + len(m.marker)

		// 次のマーカーの位置を探す
		end := len(text)
		for j := i + 1; j < len(markers); j++ {
			nextPos := strings.Index(text[contentStart:], markers[j].marker)
			if nextPos != -1 {
				end = contentStart + nextPos
				break
			}
		}

		*m.field = strings.TrimSpace(text[contentStart:end])
	}

	// マーカーが1つも見つからなかった場合はテキスト全体をIntroに
	if summary.Intro == "" && summary.Body == "" && summary.Turn == "" && summary.Conclusion == "" {
		summary.Intro = strings.TrimSpace(text)
	}

	return summary
}
