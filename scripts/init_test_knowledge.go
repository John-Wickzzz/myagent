package main

import (
	"context"
	"fmt"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"myagent/internal/model"
	"myagent/internal/service"
)

func main() {
	ctx := context.Background()

	// 1. 连接数据库
	db, err := gorm.Open(mysql.Open("agent_user:agent123@tcp(localhost:3306)/agent_db?charset=utf8mb4&parseTime=True&loc=Local"), &gorm.Config{})
	if err != nil {
		log.Fatalf("数据库连接失败：%v", err)
	}

	// 2. 初始化 Embedding 服务
	embeddingSvc := service.NewEmbeddingService(
		"sk-dd0c6aa1289842f4b423216466ac9b3b", // 👈 替换为你的 API Key
		"https://dashscope.aliyuncs.com/compatible-mode/v1",
		"text-embedding-v2",
	)

	// 3. 初始化文档服务
	docSvc := service.NewDocumentService(embeddingSvc)

	// 4. 创建测试知识库
	kb := model.KnowledgeBase{
		Name:        "项目文档",
		Description: "我的个人项目技术文档",
		OwnerID:     1,
	}
	db.Create(&kb)
	fmt.Printf("✅ 创建知识库：ID=%d\n", kb.ID)

	// 5. 创建测试文档
	doc := model.KnowledgeDocument{
		Title:           "架构设计说明",
		KnowledgeBaseID: kb.ID,
	}
	db.Create(&doc)
	fmt.Printf("✅ 创建文档：ID=%d\n", doc.ID)

	// 6. 处理文档内容（切分 + 向量化）
	content := `本项目采用 Go 语言开发，使用 Gin 框架提供 HTTP 接口。
数据库使用 MySQL 存储业务数据，Redis 缓存会话上下文。
AI 能力通过 Qwen API 实现，使用 Eino 框架进行 Agent 编排。
主要功能包括用户管理、会话管理、消息收发和知识库检索。`

	chunks, err := docSvc.ProcessDocument(ctx, content)
	if err != nil {
		log.Fatalf("文档处理失败：%v", err)
	}

	// 7. 保存片段到数据库
	for i, chunk := range chunks {
		chunk.DocumentID = doc.ID
		db.Create(chunk)
		fmt.Printf("✅ 保存片段 %d: %d 字符\n", i, len(chunk.Content))
	}

	fmt.Println("\n🎉 测试数据准备完成！")
	fmt.Println("现在可以测试知识检索功能了。")
}
