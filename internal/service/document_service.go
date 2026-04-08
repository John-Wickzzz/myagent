package service

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"myagent/internal/model"
)

// DocumentService 文档处理服务
type DocumentService struct {
	embeddingSvc *EmbeddingService
	maxChunkSize int // 每个片段最大字符数
	overlapSize  int // 片段重叠字符数（保证上下文连贯）
}

// NewDocumentService 创建文档服务
func NewDocumentService(embeddingSvc *EmbeddingService) *DocumentService {
	return &DocumentService{
		embeddingSvc: embeddingSvc,
		maxChunkSize: 500, // 默认 500 字符/片段
		overlapSize:  50,  // 默认重叠 50 字符
	}
}

// SplitDocument 将文档内容切分为片段
func (s *DocumentService) SplitDocument(content string, maxChunkSize, overlapSize int) []string {
	if maxChunkSize <= 0 {
		maxChunkSize = s.maxChunkSize
	}
	if overlapSize < 0 {
		overlapSize = s.overlapSize
	}

	var chunks []string

	// 简单切分策略：按段落切分 + 长度控制
	paragraphs := strings.Split(content, "\n\n")

	var currentChunk strings.Builder

	for _, para := range paragraphs {
		para = strings.TrimSpace(para)
		if para == "" {
			continue
		}

		// 如果当前片段 + 新段落超过限制，先保存当前片段
		if currentChunk.Len()+utf8.RuneCountInString(para) > maxChunkSize && currentChunk.Len() > 0 {
			chunks = append(chunks, currentChunk.String())
			// 保留重叠部分
			overlap := currentChunk.String()
			if len(overlap) > overlapSize {
				currentChunk.Reset()
				currentChunk.WriteString(overlap[len(overlap)-overlapSize:])
			} else {
				currentChunk.Reset()
			}
		}

		if currentChunk.Len() > 0 {
			currentChunk.WriteString("\n\n")
		}
		currentChunk.WriteString(para)
	}

	// 保存最后一个片段
	if currentChunk.Len() > 0 {
		chunks = append(chunks, currentChunk.String())
	}

	return chunks
}

// ProcessDocument 处理文档：切分 + 向量化
func (s *DocumentService) ProcessDocument(ctx context.Context, content string) ([]*model.KnowledgeChunk, error) {
	// 1. 切分文档
	chunkTexts := s.SplitDocument(content, 0, 0)

	// 2. 向量化每个片段
	var chunks []*model.KnowledgeChunk
	for i, text := range chunkTexts {
		embedding, err := s.embeddingSvc.GetEmbedding(ctx, text)
		if err != nil {
			return nil, fmt.Errorf("片段 %d 向量化失败：%v", i, err)
		}

		embeddingJSON, err := EmbeddingToJSON(embedding)
		if err != nil {
			return nil, fmt.Errorf("向量序列化失败：%v", err)
		}

		chunks = append(chunks, &model.KnowledgeChunk{
			Content:    text,
			Embedding:  embeddingJSON,
			ChunkIndex: i,
		})
	}

	return chunks, nil
}
