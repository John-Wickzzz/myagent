package main

import (
	"context"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"myagent/internal/agent/core"
	"myagent/internal/config"
	"myagent/internal/handler"
	"myagent/internal/model"
	"myagent/internal/service"
)

func main() {
	// ========== 1. 加载配置 ==========
	// 支持配置文件 + 环境变量覆盖
	// 优先级：环境变量 > 配置文件 > 默认值
	cfg, err := config.Load("configs")
	if err != nil {
		log.Fatalf("❌ 配置加载失败：%v", err)
	}
	fmt.Printf("✅ 配置加载成功 [env=%s]\n", cfg.App.Env)

	// ========== 2. 数据库连接 ==========
	// 使用配置中的 DSN
	db, err := gorm.Open(mysql.Open(cfg.Database.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Error),
	})
	if err != nil {
		log.Fatalf("❌ 数据库连接失败：%v", err)
	}
	fmt.Println("✅ 数据库连接成功！")

	// ========== 3. Redis 连接 ==========
	// 使用配置中的地址/密码/DB
	ctx := context.Background()
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	_, err = rdb.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("❌ Redis 连接失败：%v", err)
	}
	fmt.Println("✅ Redis 连接成功！")

	// ========== 4. 初始化服务 ==========
	// Embedding 服务（使用配置）
	embeddingSvc := service.NewEmbeddingService(
		cfg.Embedding.APIKey,
		cfg.Embedding.BaseURL,
		cfg.Embedding.Model,
	)
	fmt.Println("✅ Embedding 服务初始化成功！")

	// Document 服务
	_ = service.NewDocumentService(embeddingSvc)
	fmt.Println("✅ Document 服务初始化成功！")

	// LLM 服务（使用配置）
	llmSvc := service.NewLLMService(
		cfg.LLM.APIKey,
		cfg.LLM.BaseURL,
		cfg.LLM.Model,
	)
	fmt.Println("✅ LLM 服务初始化成功！")

	// Agent 服务（传入配置依赖）
	agentWrapper, err := core.NewAgentWrapper(ctx, &core.AgentConfig{
		APIKey:       cfg.LLM.APIKey,
		BaseURL:      cfg.LLM.BaseURL,
		ModelName:    cfg.LLM.Model,
		DB:           db,
		EmbeddingSvc: embeddingSvc,
	})
	if err != nil {
		log.Fatalf("❌ Agent 初始化失败：%v", err)
	}
	fmt.Println("✅ Agent 初始化成功！")

	// ========== 5. 自动迁移 ==========
	_ = db.AutoMigrate(
		&model.User{},
		&model.Session{},
		&model.Message{},
		&model.KnowledgeBase{},
		&model.KnowledgeDocument{},
		&model.KnowledgeChunk{},
	)
	fmt.Println("✅ 表结构就绪！")

	// ========== 6. 初始化 Service 和 Handler ==========
	userService := service.NewUserService(db)
	userHandler := handler.NewUserHandler(userService)

	sessionService := service.NewSessionService(db)
	sessionHandler := handler.NewSessionHandler(sessionService)

	messageService := service.NewMessageService(db, rdb, llmSvc, agentWrapper)
	messageHandler := handler.NewMessageHandler(messageService)

	// ========== 7. 路由注册 ==========
	// 生产环境关闭调试日志
	if cfg.IsProd() {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": cfg.App.Name + " is running!",
			"env":     cfg.App.Env,
		})
	})

	api := r.Group("/api")
	{
		// 用户
		api.POST("/register", userHandler.Register)
		api.POST("/login", userHandler.Login)
		// 会话
		api.POST("/sessions", sessionHandler.CreateSession)
		api.GET("/sessions", sessionHandler.GetSessions)
		api.GET("/sessions/:id", sessionHandler.GetSessionByID)
		api.DELETE("/sessions/:id", sessionHandler.DeleteSession)
		// 消息
		api.POST("/sessions/:id/messages", messageHandler.SendMessage)
		api.GET("/sessions/:id/messages", messageHandler.GetMessages)
		api.POST("/sessions/:id/messages/sse", messageHandler.SendMessageSSE)
	}

	// ========== 8. 启动服务器 ==========
	// 使用配置中的端口
	addr := fmt.Sprintf(":%d", cfg.App.Port)
	fmt.Printf("🚀 服务器启动成功！监听端口：%d [env=%s]\n", cfg.App.Port, cfg.App.Env)
	if err := r.Run(addr); err != nil {
		log.Fatalf("❌ 服务器启动失败：%v", err)
	}
}
