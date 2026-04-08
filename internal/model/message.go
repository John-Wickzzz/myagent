package model

// Message 消息表
type Message struct {
	BaseModel
	SessionID uint   `gorm:"index;not null" json:"session_id"` // 外键关联会话
	Role      string `gorm:"size:32;not null" json:"role"`     // user/assistant/system
	Content   string `gorm:"type:text;not null" json:"content"`
	Tokens    int    `gorm:"default:0" json:"tokens"`          // 预留：记录 token 消耗
}