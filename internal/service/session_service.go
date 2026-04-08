package service

import (
	"errors"

	"gorm.io/gorm"

	"myagent/internal/model"
)

// SessionService 会话服务
type SessionService struct {
	db *gorm.DB
}

// NewSessionService 构造函数
func NewSessionService(db *gorm.DB) *SessionService {
	return &SessionService{db: db}
}

// CreateSessionRequest 创建会话请求参数
type CreateSessionRequest struct {
	Title string `json:"title" binding:"max=128"`
}

// CreateSession 创建会话
func (s *SessionService) CreateSession(userID uint, req *CreateSessionRequest) (*model.Session, error) {
	// 如果标题为空，使用默认标题
	title := req.Title
	if title == "" {
		title = "新会话"
	}

	session := model.Session{
		UserID: userID,
		Title:  title,
	}

	if err := s.db.Create(&session).Error; err != nil {
		return nil, err
	}

	return &session, nil
}

// GetSessions 获取用户的所有会话列表
func (s *SessionService) GetSessions(userID uint) ([]model.Session, error) {
	var sessions []model.Session
	err := s.db.Where("user_id = ? AND deleted_at IS NULL", userID).
		Order("created_at DESC").
		Find(&sessions).Error
	if err != nil {
		return nil, err
	}
	return sessions, nil
}

// GetSessionByID 获取指定会话详情
func (s *SessionService) GetSessionByID(sessionID uint, userID uint) (*model.Session, error) {
	var session model.Session
	err := s.db.Where("id = ? AND user_id = ? AND deleted_at IS NULL", sessionID, userID).
		First(&session).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("会话不存在")
		}
		return nil, err
	}
	return &session, nil
}

// DeleteSession 删除会话（软删除）
func (s *SessionService) DeleteSession(sessionID uint, userID uint) error {
	result := s.db.Model(&model.Session{}).
		Where("id = ? AND user_id = ? AND deleted_at IS NULL", sessionID, userID).
		Update("deleted_at", gorm.Expr("NOW()"))

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("会话不存在")
	}
	return nil
}