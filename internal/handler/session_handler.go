package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"myagent/internal/service"
)

// SessionHandler 会话相关接口
type SessionHandler struct {
	sessionService *service.SessionService
}

// NewSessionHandler 构造函数
func NewSessionHandler(sessionService *service.SessionService) *SessionHandler {
	return &SessionHandler{sessionService: sessionService}
}

// CreateSession 创建会话接口
func (h *SessionHandler) CreateSession(c *gin.Context) {
	// TODO: 从 Token 中获取用户 ID（阶段 1 先简化处理）
	userID, err := h.extractUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未授权"})
		return
	}

	var req service.CreateSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误：" + err.Error()})
		return
	}

	session, err := h.sessionService.CreateSession(userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "会话创建成功",
		"data":    session,
	})
}

// GetSessions 获取会话列表接口
func (h *SessionHandler) GetSessions(c *gin.Context) {
	userID, err := h.extractUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未授权"})
		return
	}

	sessions, err := h.sessionService.GetSessions(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "获取成功",
		"data":    sessions,
	})
}

// GetSessionByID 获取会话详情接口
func (h *SessionHandler) GetSessionByID(c *gin.Context) {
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

	session, err := h.sessionService.GetSessionByID(uint(sessionID), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "获取成功",
		"data":    session,
	})
}

// DeleteSession 删除会话接口
func (h *SessionHandler) DeleteSession(c *gin.Context) {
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

	err = h.sessionService.DeleteSession(uint(sessionID), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "删除成功",
	})
}

// extractUserID 从请求中提取用户 ID（简化版）
func (h *SessionHandler) extractUserID(c *gin.Context) (uint, error) {
	// 阶段 1：从 Header 获取 Token
	token := c.GetHeader("Authorization")
	if token == "" {
		// 开发环境允许无 Token，默认用户 ID 为 1
		return 1, nil
	}
	// 这里应该解析 Token 获取用户 ID，阶段 1 先简化
	return service.ExtractUserIDFromToken(token)
}
