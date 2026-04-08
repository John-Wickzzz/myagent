package skills

import (
	"github.com/cloudwego/eino/components/tool"
	"gorm.io/gorm"

	"myagent/internal/service"
)

// SkillRegistry 技能注册表
type SkillRegistry struct {
	tools []tool.BaseTool
}

// NewSkillRegistry 创建技能注册表
func NewSkillRegistry() *SkillRegistry {
	return &SkillRegistry{
		tools: make([]tool.BaseTool, 0),
	}
}

// Register 注册技能
func (r *SkillRegistry) Register(t tool.BaseTool) {
	r.tools = append(r.tools, t)
}

// RegisterBuiltin 注册内置技能
func (r *SkillRegistry) RegisterBuiltin() {
	// 注册时间查询技能
	r.Register(NewTimeTool())
}

// RegisterKnowledgeTool 动态注册知识检索技能
func (r *SkillRegistry) RegisterKnowledgeTool(db *gorm.DB, embeddingSvc *service.EmbeddingService) {
	r.Register(NewKnowledgeTool(&KnowledgeToolConfig{
		DB:           db,
		EmbeddingSvc: embeddingSvc,
		DefaultTopK:  3,
	}))
}

// GetTools 获取所有注册的技能
func (r *SkillRegistry) GetTools() []tool.BaseTool {
	return r.tools
}
