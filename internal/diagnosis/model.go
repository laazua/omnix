package diagnosis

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

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model    string        `json:"model"`
	Messages []ChatMessage `json:"messages"`
}

type chatResponse struct {
	Choices []struct {
		Message ChatMessage `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func CallOpenAICompatible(ctx context.Context, baseURL, apiKey, model string, messages []ChatMessage) (string, error) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" || strings.TrimSpace(model) == "" {
		return "", fmt.Errorf("模型配置不完整")
	}
	if strings.TrimSpace(apiKey) == "" {
		return "", fmt.Errorf("模型 API Key 未配置")
	}
	body, _ := json.Marshal(chatRequest{Model: model, Messages: messages})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var cr chatResponse
	if err := json.Unmarshal(b, &cr); err != nil {
		return "", fmt.Errorf("模型响应解析失败: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if cr.Error != nil && cr.Error.Message != "" {
			return "", fmt.Errorf("模型调用失败: %s", cr.Error.Message)
		}
		return "", fmt.Errorf("模型调用失败: HTTP %d", resp.StatusCode)
	}
	if len(cr.Choices) == 0 {
		return "", fmt.Errorf("模型未返回结果")
	}
	return strings.TrimSpace(cr.Choices[0].Message.Content), nil
}

// TestOpenAICompatible performs a minimal probe request to validate model config.
func TestOpenAICompatible(ctx context.Context, baseURL, apiKey, model string) error {
	_, err := CallOpenAICompatible(ctx, baseURL, apiKey, model, []ChatMessage{{Role: "user", Content: "reply with ok"}})
	if err != nil {
		return err
	}
	return nil
}
