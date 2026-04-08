package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"myagent/internal/service"
)

// MessageHandler 消息相关接口
type MessageHandler struct {
	messageService *service.MessageService
}

// NewMessageHandler 构造函数
func NewMessageHandler(messageService *service.MessageService) *MessageHandler {
	return &MessageHandler{messageService: messageService}
}

// SendMessage 发送消息接口
func (h *MessageHandler) SendMessage(c *gin.Context) {
	userID, err := h.extractUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未授权"})
		return
	}

	sessionIDStr := c.Param("id")
	sessionID, err := strconv.ParseUint(sessionIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的会话 ID"})
		return
	}

	var req service.SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误：" + err.Error()})
		return
	}

	message, err := h.messageService.SendMessage(uint(sessionID), userID, &req)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "消息发送成功",
		"data":    message,
	})
}

// GetMessages 获取消息列表接口
func (h *MessageHandler) GetMessages(c *gin.Context) {
	userID, err := h.extractUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未授权"})
		return
	}

	sessionIDStr := c.Param("id")
	sessionID, err := strconv.ParseUint(sessionIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的会话 ID"})
		return
	}

	messages, err := h.messageService.GetMessages(uint(sessionID), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "获取成功",
		"data":    messages,
	})
}

// extractUserID 从请求中提取用户 ID（复用 session_handler 的逻辑）
func (h *MessageHandler) extractUserID(c *gin.Context) (uint, error) {
	token := c.GetHeader("Authorization")
	if token == "" {
		return 1, nil // 开发环境默认用户 ID 1
	}
	return service.ExtractUserIDFromToken(token)
}

// SendMessageSSE 流式发送消息（SSE）
func (h *MessageHandler) SendMessageSSE(c *gin.Context) {
	sessionID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(400, gin.H{"error": "无效的会话 ID"})
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		userID = uint(1) // MVP 阶段临时用
	}

	var req service.SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "请求参数错误"})
		return
	}

	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		c.JSON(500, gin.H{"error": "不支持流式响应"})
		return
	}

	err = h.messageService.SendMessageStream(uint(sessionID), userID.(uint), &req, c.Writer, flusher)
	if err != nil {
		// 错误已在流中发送
		return
	}
}
