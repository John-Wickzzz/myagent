package skills

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"gorm.io/gorm"

	"myagent/internal/model"
	"myagent/internal/service"
)

// KnowledgeInput 知识检索工具的输入
type KnowledgeInput struct {
	Query           string `json:"query" jsonschema_description:"用户的问题或查询关键词"`
	KnowledgeBaseID uint   `json:"knowledge_base_id,omitempty" jsonschema_description:"知识库 ID，如果不指定则搜索所有知识库"`
	TopK            int    `json:"top_k,omitempty" jsonschema_description:"返回最相关的片段数量，默认 3"`
}

// KnowledgeResult 知识检索结果项
type KnowledgeResult struct {
	Content    string  `json:"content"`
	Similarity float64 `json:"similarity"`
	Source     string  `json:"source,omitempty"`
}

// KnowledgeOutput 知识检索工具的输出
type KnowledgeOutput struct {
	Results []KnowledgeResult `json:"results"`
	Answer  string            `json:"answer,omitempty" jsonschema_description:"基于检索结果的简要回答"`
}

// KnowledgeToolConfig 知识工具配置
type KnowledgeToolConfig struct {
	DB           *gorm.DB
	EmbeddingSvc *service.EmbeddingService
	DefaultTopK  int
}

// NewKnowledgeTool 创建知识检索工具
func NewKnowledgeTool(cfg *KnowledgeToolConfig) tool.InvokableTool {
	topK := cfg.DefaultTopK
	if topK <= 0 {
		topK = 3
	}

	knowledgeTool, err := utils.InferTool(
		"search_knowledge",
		"从知识库中检索相关信息。当用户询问项目文档、产品说明、技术细节、公司政策等专业问题时使用此工具。",
		func(ctx context.Context, input *KnowledgeInput) (output *KnowledgeOutput, err error) {
			// 1. 获取查询向量
			queryVec, err := cfg.EmbeddingSvc.GetEmbedding(ctx, input.Query)
			if err != nil {
				return nil, fmt.Errorf("查询向量化失败：%v", err)
			}

			// 2. 构建查询条件
			query := cfg.DB.Model(&model.KnowledgeChunk{}).
				Where("knowledge_chunks.deleted_at IS NULL").
				Joins("JOIN knowledge_documents ON knowledge_chunks.document_id = knowledge_documents.id AND knowledge_documents.deleted_at IS NULL").
				Select("knowledge_chunks.id, knowledge_chunks.content, knowledge_chunks.embedding, knowledge_documents.title as source")
			if input.KnowledgeBaseID > 0 {
				query = query.Where("knowledge_documents.knowledge_base_id = ?", input.KnowledgeBaseID)
			}

			// 3. 获取候选片段（先限制数量，避免全表扫描）
			var candidates []struct {
				ID        uint
				Content   string
				Embedding string
				Source    string
			}
			if err := query.Limit(50).Find(&candidates).Error; err != nil {
				return nil, fmt.Errorf("查询知识库失败：%v", err)
			}

			if len(candidates) == 0 {
				return &KnowledgeOutput{
					Results: []KnowledgeResult{},
					Answer:  "未在知识库中找到相关信息。",
				}, nil
			}

			// 4. 计算相似度并排序
			type scored struct {
				Content    string
				Similarity float64
				Source     string
			}
			var scoredList []scored
			for _, c := range candidates {
				vec, err := service.JSONToEmbedding(c.Embedding)
				if err != nil {
					continue
				}
				sim := service.CosineSimilarity(queryVec, vec)
				scoredList = append(scoredList, scored{
					Content:    c.Content,
					Similarity: sim,
					Source:     c.Source,
				})
			}

			// 5. 简单排序（冒泡）
			for i := 0; i < len(scoredList)-1; i++ {
				for j := i + 1; j < len(scoredList); j++ {
					if scoredList[j].Similarity > scoredList[i].Similarity {
						scoredList[i], scoredList[j] = scoredList[j], scoredList[i]
					}
				}
			}

			// 6. 取 Top K
			resultTopK := input.TopK
			if resultTopK <= 0 {
				resultTopK = topK
			}
			if resultTopK > len(scoredList) {
				resultTopK = len(scoredList)
			}

			// 7. 构建输出
			var results []KnowledgeResult
			// 👇 找到构建 results 的循环（约第 145-160 行）

			// 添加调试日志：打印所有候选片段的相似度
			fmt.Printf("🔍 [KnowledgeTool] 候选片段相似度：")
			for i, s := range scoredList {
				if i < 10 { // 只打印前 10 个
					fmt.Printf("%.4f ", s.Similarity)
				}
			}
			fmt.Println()

			// 👇 临时将阈值改为 0.0（不过滤），用于调试
			for i := 0; i < resultTopK; i++ {
				// if scoredList[i].Similarity < 0.3 {  // 👈 原代码
				if scoredList[i].Similarity < 0.0 { // 👈 临时改为 0.0
					continue
				}
				results = append(results, struct {
					Content    string  `json:"content"`
					Similarity float64 `json:"similarity"`
					Source     string  `json:"source,omitempty"`
				}{
					Content:    scoredList[i].Content,
					Similarity: scoredList[i].Similarity,
					Source:     scoredList[i].Source,
				})
			}

			// 8. 生成简要回答
			var answer string
			if len(results) > 0 {
				answer = "根据知识库信息："
				for i, r := range results {
					if i >= 2 {
						break
					}
					answer += fmt.Sprintf("\n- %s", r.Content)
				}
			}

			return &KnowledgeOutput{
				Results: results,
				Answer:  answer,
			}, nil
		},
	)
	if err != nil {
		panic("failed to create knowledge tool: " + err.Error())
	}

	return knowledgeTool
}
