package service

import (
	"context"
	"fmt"

	openai "github.com/sashabaranov/go-openai"
)

// LLMService AI 服务
type LLMService struct {
	client *openai.Client
}

// NewLLMService 构造函数（适配 Qwen）
func NewLLMService(apiKey string, baseURL string, model string) *LLMService {
	config := openai.DefaultConfig(apiKey)

	// 如果提供了自定义 BaseURL，则使用（Qwen 需要）
	if baseURL != "" {
		config.BaseURL = baseURL
	}

	client := openai.NewClientWithConfig(config)

	// 存储模型名称供后续使用
	_ = model // 可在 Chat 方法中使用

	return &LLMService{client: client}
}

// ChatRequest 对话请求
type ChatRequest struct {
	Messages []openai.ChatCompletionMessage
	Model    string // 模型名称
}

// Chat 调用 LLM 生成回复
func (s *LLMService) Chat(ctx context.Context, req *ChatRequest) (string, error) {
	model := req.Model
	if model == "" {
		model = openai.GPT3Dot5Turbo // 默认值
	}

	resp, err := s.client.CreateChatCompletion(
		ctx,
		openai.ChatCompletionRequest{
			Model:    model,
			Messages: req.Messages,
		},
	)
	if err != nil {
		return "", fmt.Errorf("LLM 调用失败：%v", err)
	}

	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("LLM 返回空响应")
	}

	return resp.Choices[0].Message.Content, nil
}
