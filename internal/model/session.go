package model

// Session 会话表
type Session struct {
	BaseModel
	UserID  uint   `gorm:"index;not null" json:"user_id"` // 外键关联用户
	Title   string `gorm:"size:128;default:'新会话'" json:"title"`
}