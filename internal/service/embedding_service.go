package service

import (
	"context"
	"encoding/json"
	"fmt"

	openai "github.com/sashabaranov/go-openai"
)

// EmbeddingService 向量服务（调用 Qwen Embedding API）
type EmbeddingService struct {
	client *openai.Client
	model  string
}

// NewEmbeddingService 创建向量服务
func NewEmbeddingService(apiKey string, baseURL string, model string) *EmbeddingService {
	config := openai.DefaultConfig(apiKey)
	if baseURL != "" {
		config.BaseURL = baseURL
	}
	return &EmbeddingService{
		client: openai.NewClientWithConfig(config),
		model:  model,
	}
}

// GetEmbedding 获取文本的向量表示
func (s *EmbeddingService) GetEmbedding(ctx context.Context, text string) ([]float64, error) {
	resp, err := s.client.CreateEmbeddings(ctx, openai.EmbeddingRequest{
		Input: []string{text},
		Model: openai.EmbeddingModel(s.model),
	})
	if err != nil {
		return nil, fmt.Errorf("embedding API 调用失败：%v", err)
	}

	if len(resp.Data) == 0 {
		return nil, fmt.Errorf("embedding 返回空结果")
	}

	// 转换 []float32 为 []float64
	embedding := make([]float64, len(resp.Data[0].Embedding))
	for i, v := range resp.Data[0].Embedding {
		embedding[i] = float64(v)
	}

	return embedding, nil
}

// EmbeddingToJSON 向量转 JSON 字符串（用于存储）
func EmbeddingToJSON(vec []float64) (string, error) {
	data, err := json.Marshal(vec)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// JSONToEmbedding JSON 字符串转向量（用于读取）
func JSONToEmbedding(jsonStr string) ([]float64, error) {
	var vec []float64
	err := json.Unmarshal([]byte(jsonStr), &vec)
	return vec, err
}
