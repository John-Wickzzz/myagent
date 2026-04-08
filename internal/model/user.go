package model

// User 用户表
// 对应数据库表名：users (GORM 会自动将 User 转为复数 users)
type User struct {
	BaseModel           // 嵌入基础字段
	Username    string  `gorm:"uniqueIndex;size:64;not null" json:"username"`
	Password    string  `gorm:"size:255;not null" json:"-"` // 密码绝不返回前端
}