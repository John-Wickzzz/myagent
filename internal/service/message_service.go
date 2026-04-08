package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"myagent/internal/model"

	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
)

// Agent 接口定义，避免循环依赖
type Agent interface {
	Query(ctx context.Context, query string) (string, error)
	QueryStream(ctx context.Context, query string, onToken func(string)) (string, error)
}

// MessageService 消息服务
type MessageService struct {
	db    *gorm.DB
	redis *redis.Client
	llm   *LLMService
	agent Agent
	ctx   context.Context
}

// NewMessageService 构造函数（增加 Redis 和 LLM 依赖）
func NewMessageService(db *gorm.DB, rdb *redis.Client, llm *LLMService, agent Agent) *MessageService {
	return &MessageService{db: db, redis: rdb, llm: llm, agent: agent, ctx: context.Background()}
}

// SendMessageRequest 发送消息请求
type SendMessageRequest struct {
	Content string `json:"content" binding:"required,min=1,max=10000"`
	Role    string `json:"role" binding:"required,oneof=user assistant system"`
}

// SendMessage 发送消息（增强版：自动触发 AI 回复）
func (s *MessageService) SendMessage(sessionID, userID uint, req *SendMessageRequest) (*model.Message, error) {
	// 1. 验证会话权限
	var session model.Session
	err := s.db.Where("id = ? AND user_id = ? AND deleted_at IS NULL", sessionID, userID).First(&session).Error
	if err != nil {
		return nil, errors.New("会话不存在或无权限")
	}

	// 2. 保存用户消息到 MySQL
	userMsg := model.Message{
		SessionID: sessionID,
		Role:      req.Role,
		Content:   req.Content,
	}
	if err := s.db.Create(&userMsg).Error; err != nil {
		return nil, err
	}

	// 3. 更新 Redis 上下文（确保最新消息在 Redis 中）
	redisKey := fmt.Sprintf("session:%d:context", sessionID)
	msgJSON, _ := json.Marshal(map[string]string{"role": req.Role, "content": req.Content})
	s.redis.LPush(s.ctx, redisKey, msgJSON)
	// 保持最近 20 条消息
	s.redis.LTrim(s.ctx, redisKey, 0, 19)

	// 4. 仅当用户发送消息时触发 AI 回复
	if req.Role == "user" {
		go func() {
			// 异步处理，避免阻塞主请求
			// 传入当前消息内容，确保即使 Redis 写入延迟也能正确处理
			s.processAIReply(sessionID, redisKey, req.Content)
		}()
	}

	return &userMsg, nil
}

// processAIReply 处理 AI 回复逻辑
// 参数：
//   - sessionID: 会话 ID
//   - redisKey: Redis 中存储上下文的 key
//   - currentUserMessage: 当前触发回复的用户消息内容（兜底，防止从 Redis 读取失败）
func (s *MessageService) processAIReply(sessionID uint, redisKey string, currentUserMessage string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("❌ [processAIReply] panic recovered: %v\n", r)
		}
	}()
	// 👇 调试日志
	fmt.Printf("🔍 [processAIReply] 开始处理会话 %d 的消息：%q\n", sessionID, currentUserMessage)

	// 验证会话存在（简化：不验证用户，因为已经在前端验证过）
	var session model.Session
	if err := s.db.Where("id = ? AND deleted_at IS NULL", sessionID).First(&session).Error; err != nil {
		fmt.Printf("❌ [processAIReply] 会话 %d 不存在或已删除: %v\n", sessionID, err)
		return
	}
	fmt.Printf("✅ [processAIReply] 会话验证通过，用户 ID: %d\n", session.UserID)

	// 1. 从 Redis 获取完整上下文（用于多轮对话）
	// LPush 是头部插入，所以索引 0 是最新消息
	vals, err := s.redis.LRange(s.ctx, redisKey, 0, -1).Result()
	if err != nil {
		fmt.Printf("⚠️  [processAIReply] Redis 读取错误：%v，使用当前消息作为兜底\n", err)
	}

	// 2. 构建用户问题
	// 优先使用传入的当前消息（确保准确性），如果为空则从 Redis 兜底读取
	userMessage := currentUserMessage
	if userMessage == "" && len(vals) > 0 {
		// 从 Redis 第一条（最新消息）提取用户内容
		var firstMsg map[string]string
		if json.Unmarshal([]byte(vals[0]), &firstMsg) == nil && firstMsg["role"] == "user" {
			userMessage = firstMsg["content"]
		}
	}

	if userMessage == "" {
		fmt.Printf("⚠️  [processAIReply] 无法获取有效用户消息，跳过处理\n")
		return
	}

	// 3. 使用 Agent 处理（替代直接调用 LLM）
	// Agent 内部会根据 Instruction 决定是否调用工具
	replyContent, err := s.agent.Query(s.ctx, userMessage)
	if err != nil {
		fmt.Printf("❌ [processAIReply] Agent 回复失败：%v\n", err)
		return
	}

	// 👇 调试日志
	fmt.Printf("✅ [processAIReply] Agent 回复：%q\n", replyContent)

	// 4. 保存 AI 回复到 MySQL
	aiMsg := model.Message{
		SessionID: sessionID,
		Role:      "assistant",
		Content:   replyContent,
	}
	if err := s.db.Create(&aiMsg).Error; err != nil {
		fmt.Printf("❌ [processAIReply] 保存 AI 回复到 MySQL 失败：%v\n", err)
		return
	}
	fmt.Printf("✅ [processAIReply] AI 回复保存成功，消息 ID: %d\n", aiMsg.ID)

	// 5. 更新 Redis 上下文（将 AI 回复也加入，保持对话连续性）
	aiMsgJSON, _ := json.Marshal(map[string]string{"role": "assistant", "content": replyContent})
	s.redis.LPush(s.ctx, redisKey, aiMsgJSON)
	s.redis.LTrim(s.ctx, redisKey, 0, 19)
}

// GetMessages 获取会话的所有消息
func (s *MessageService) GetMessages(sessionID, userID uint) ([]model.Message, error) {
	// 1. 验证会话权限
	var session model.Session
	err := s.db.Where("id = ? AND user_id = ? AND deleted_at IS NULL", sessionID, userID).First(&session).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("会话不存在或无权限")
		}
		return nil, err
	}

	// 2. 查询消息列表（按时间正序，方便前端渲染）
	var messages []model.Message
	err = s.db.Where("session_id = ? AND deleted_at IS NULL", sessionID).
		Order("created_at ASC").
		Find(&messages).Error
	return messages, err
}

// SendMessageStream 流式发送消息
func (s *MessageService) SendMessageStream(sessionID, userID uint, req *SendMessageRequest, w http.ResponseWriter, flusher http.Flusher) error {
	// 1. 验证会话权限
	var session model.Session
	err := s.db.Where("id = ? AND user_id = ? AND deleted_at IS NULL", sessionID, userID).First(&session).Error
	if err != nil {
		return errors.New("会话不存在或无权限")
	}

	// 2. 保存用户消息到 MySQL
	userMsg := model.Message{
		SessionID: sessionID,
		Role:      req.Role,
		Content:   req.Content,
	}
	if err := s.db.Create(&userMsg).Error; err != nil {
		return err
	}

	// 3. 更新 Redis 上下文
	redisKey := fmt.Sprintf("session:%d:context", sessionID)
	msgJSON, _ := json.Marshal(map[string]string{"role": req.Role, "content": req.Content})
	s.redis.LPush(s.ctx, redisKey, msgJSON)
	s.redis.LTrim(s.ctx, redisKey, 0, 19)

	// 4. 设置 SSE 响应头
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	// 5. 发送用户消息确认
	s.sendSSEEvent(w, flusher, "token", map[string]string{"content": "..."})

	// 6. 流式调用 Agent
	var aiContent strings.Builder
	_, err = s.agent.QueryStream(s.ctx, req.Content, func(token string) {
		aiContent.WriteString(token)
		s.sendSSEEvent(w, flusher, "token", map[string]string{"content": token})
	})

	if err != nil {
		s.sendSSEEvent(w, flusher, "error", map[string]string{"message": err.Error()})
		return err
	}

	// 7. 保存 AI 回复到 MySQL
	aiMsg := model.Message{
		SessionID: sessionID,
		Role:      "assistant",
		Content:   aiContent.String(),
	}
	s.db.Create(&aiMsg)

	// 8. 更新 Redis 上下文
	aiMsgJSON, _ := json.Marshal(map[string]string{"role": "assistant", "content": aiContent.String()})
	s.redis.LPush(s.ctx, redisKey, aiMsgJSON)
	s.redis.LTrim(s.ctx, redisKey, 0, 19)

	// 9. 发送完成事件
	s.sendSSEEvent(w, flusher, "done", map[string]any{
		"message_id": aiMsg.ID,
		"content":    aiContent.String(),
	})

	return nil
}

// sendSSEEvent 发送 SSE 事件
func (s *MessageService) sendSSEEvent(w http.ResponseWriter, flusher http.Flusher, eventType string, data any) {
	jsonData, _ := json.Marshal(data)
	fmt.Fprintf(w, "event: %s\ndata: %s\n\n", eventType, jsonData)
	flusher.Flush()
}
