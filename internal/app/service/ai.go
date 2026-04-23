package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

// AIService 调用 OpenAI 兼容视觉 API 识别图片内容，生成标签和备注。
// 通过环境变量配置：AI_API_KEY、AI_API_BASE（默认 https://api.openai.com/v1）、AI_MODEL（默认 gpt-4o）。
type AIService struct{}

type aiRecognizeResult struct {
	Tags   []string `json:"tags"`
	Remark string   `json:"remark"`
}

var aiPrompt = `请分析这张图片，用 JSON 格式返回以下内容（不要有任何额外文字，只返回 JSON）：
{
  "tags": ["标签1", "标签2", ...],   // 5~10 个中文标签，描述图片的主体、场景、风格、色调等
  "remark": "一句话中文描述图片内容" // 50字以内
}`

func (s *AIService) Recognize(ctx context.Context, imageURL string) (*aiRecognizeResult, error) {
	apiKey := os.Getenv("AI_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("未配置 AI_API_KEY")
	}
	base := os.Getenv("AI_API_BASE")
	if base == "" {
		base = "https://api.openai.com/v1"
	}
	model := os.Getenv("AI_MODEL")
	if model == "" {
		model = "gpt-4o"
	}

	reqBody := map[string]any{
		"model": model,
		"messages": []map[string]any{
			{
				"role": "user",
				"content": []map[string]any{
					{"type": "text", "text": aiPrompt},
					{"type": "image_url", "image_url": map[string]string{"url": imageURL, "detail": "low"}},
				},
			},
		},
		"max_tokens": 512,
	}

	body, _ := json.Marshal(reqBody)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(base, "/")+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("AI API 返回错误 %d: %s", resp.StatusCode, string(raw))
	}

	var apiResp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &apiResp); err != nil {
		return nil, err
	}
	if len(apiResp.Choices) == 0 {
		return nil, fmt.Errorf("AI API 无返回内容")
	}

	content := apiResp.Choices[0].Message.Content
	// 提取 JSON 块（有时会被 markdown 包裹）
	if i := strings.Index(content, "{"); i >= 0 {
		if j := strings.LastIndex(content, "}"); j > i {
			content = content[i : j+1]
		}
	}

	var result aiRecognizeResult
	if err := json.Unmarshal([]byte(content), &result); err != nil {
		return nil, fmt.Errorf("解析 AI 返回失败: %v, 原文: %s", err, content)
	}
	return &result, nil
}
