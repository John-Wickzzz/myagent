package model

import "time"

// KnowledgeBase 知识库元数据
type KnowledgeBase struct {
	ID          uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string     `gorm:"uniqueIndex;size:128;not null" json:"name"` // 知识库名称
	Description string     `gorm:"size:512" json:"description"`               // 描述
	OwnerID     uint       `gorm:"index;not null" json:"owner_id"`            // 所属用户
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   *time.Time `gorm:"index" json:"-"`
}

// KnowledgeDocument 文档元数据
type KnowledgeDocument struct {
	ID              uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	Title           string     `gorm:"size:255;not null" json:"title"`          // 文档标题
	FileName        string     `gorm:"size:255" json:"file_name"`               // 原始文件名
	KnowledgeBaseID uint       `gorm:"index;not null" json:"knowledge_base_id"` // 所属知识库
	WordCount       int        `gorm:"default:0" json:"word_count"`             // 字数
	ChunkCount      int        `gorm:"default:0" json:"chunk_count"`            // 切分片段数
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	DeletedAt       *time.Time `gorm:"index" json:"-"`
}

// KnowledgeChunk 文档切分片段 + 向量（核心表）
type KnowledgeChunk struct {
	ID         uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	DocumentID uint       `gorm:"index;not null" json:"document_id"` // 所属文档
	Content    string     `gorm:"type:text;not null" json:"content"` // 文本内容
	Embedding  string     `gorm:"type:json;not null" json:"-"`       // 向量数据（存储为 JSON 数组）
	ChunkIndex int        `gorm:"not null" json:"chunk_index"`       // 片段序号
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	DeletedAt  *time.Time `gorm:"index" json:"-"`
}
