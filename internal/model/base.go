package model

import "time"

// BaseModel 所有表的公共字段
type BaseModel struct {
	ID        uint       `gorm:"primaryKey;autoIncrement" json:"id"`//告诉 GORM 这是主键，自增。
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `gorm:"index" json:"-"` // 软删除，不返回给前端
}