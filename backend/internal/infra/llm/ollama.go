package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Summarizer はLLMによるテキスト要約インターフェース
type Summarizer interface {
	Summarize(ctx context.Context, title, content string) (string, error)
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
			Timeout: 120 * time.Second,
		},
	}
}

// Summarize は記事タイトルと内容からLLM要約を生成
func (c *OllamaClient) Summarize(ctx context.Context, title, content string) (string, error) {
	// コンテンツが短すぎる場合はそのまま返す
	if len([]rune(content)) < 30 {
		return content, nil
	}

	// コンテンツを500文字に制限（推論時間短縮のため）
	runes := []rune(content)
	if len(runes) > 500 {
		content = string(runes[:500])
	}

	prompt := fmt.Sprintf(`以下のIT関連記事を日本語で1〜2文（50文字以内）に要約してください。
専門用語はそのまま使ってください。要約のみを出力し、余計な前置きは不要です。

タイトル: %s
内容: %s

要約:`, title, content)

	req := ollamaRequest{
		Model:  c.model,
		Prompt: prompt,
		Stream: false,
		Options: map[string]interface{}{
			"temperature": 0.3,
			"num_predict": 100,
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

	summary := strings.TrimSpace(ollamaResp.Response)
	if summary == "" {
		return title, nil
	}

	return summary, nil
}
