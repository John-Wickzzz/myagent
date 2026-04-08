package core

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloudwego/eino-examples/components/tool/middlewares/jsonfix"
	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
	"gorm.io/gorm"

	"myagent/internal/agent/skills"
	"myagent/internal/service"
)

// AgentConfig Agent 配置

// AgentWrapper Agent 封装器
type AgentWrapper struct {
	runner *adk.Runner
}

// AgentConfig Agent 配置
type AgentConfig struct {
	APIKey       string
	BaseURL      string
	ModelName    string
	DB           *gorm.DB                  // 👈 新增
	EmbeddingSvc *service.EmbeddingService // 👈 新增
}

// NewAgentWrapper 创建 Agent 封装器
func NewAgentWrapper(ctx context.Context, cfg *AgentConfig) (*AgentWrapper, error) {
	// 1. 初始化 ChatModel (Qwen)
	chatModel, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
		Model:   cfg.ModelName,
		APIKey:  cfg.APIKey,
		BaseURL: cfg.BaseURL,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create chat model: %w", err)
	}

	// 2. 初始化技能注册表
	skillRegistry := skills.NewSkillRegistry()
	skillRegistry.RegisterBuiltin()

	// 👇 新增：注册知识检索技能
	if cfg.DB != nil && cfg.EmbeddingSvc != nil {
		skillRegistry.RegisterKnowledgeTool(cfg.DB, cfg.EmbeddingSvc)
	}

	// 3. 获取工具列表并打印调试日志
	tools := skillRegistry.GetTools()
	fmt.Printf("🔧 [Agent] 准备绑定工具数量：%d\n", len(tools))
	for _, t := range tools {
		info, _ := t.Info(ctx)
		fmt.Printf("   - 工具：%s | 描述：%s\n", info.Name, info.Desc)
	}

	// 4. 创建 ChatModelAgent
	agent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "Assistant",
		Description: "一个智能助手，可以回答问题和使用工具",
		Instruction: `你是一个智能助手，具备工具调用能力。

【可用工具】
- get_current_time: 获取当前准确时间。
  触发条件：用户询问"时间"、"几点"、"日期"、"星期"、"现在"、"当前时间"等任何时间相关问题。

- search_knowledge: 从知识库中检索相关信息。
  触发条件：用户询问项目文档、产品说明、技术细节、公司政策、架构设计等专业问题。

【执行规则】
1. 当用户问题包含时间相关关键词时，必须调用 get_current_time 工具
2. 当用户询问专业知识/文档时，必须调用 search_knowledge 工具
3. 禁止自己编造时间或专业知识，必须使用工具获取
4. 工具返回结果后，用自然中文回复
5. 其他问题直接回答，不要调用工具

【回复要求】
- 始终使用中文回复
- 保持简洁友好`,
		Model: chatModel,
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: tools,
				ToolCallMiddlewares: []compose.ToolMiddleware{
					jsonfix.Middleware(),
				},
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create agent: %w", err)
	}

	// 5. 创建 Runner
	runner := adk.NewRunner(ctx, adk.RunnerConfig{
		Agent:           agent,
		EnableStreaming: false,
		CheckPointStore: nil,
	})

	return &AgentWrapper{
		runner: runner,
	}, nil
}

func (a *AgentWrapper) Query(ctx context.Context, query string) (string, error) {
	fmt.Printf("🔍 [Agent] 开始处理查询: %q\n", query)

	iter := a.runner.Query(ctx, query)

	var lastContent string
	var toolCalled bool // 👈 新增标记

	for {
		event, ok := iter.Next()
		if !ok {
			break
		}
		if event.Err != nil {
			fmt.Printf("❌ [Agent] Event 错误：%v\n", event.Err)
			return "", event.Err
		}

		if event.Output != nil && event.Output.MessageOutput != nil {
			msg, err := event.Output.MessageOutput.GetMessage()
			if err == nil && msg != nil {
				fmt.Printf("📝 [Agent] 消息 [Role:%s]：%s\n", msg.Role, msg.Content)

				// 👇 检查工具调用
				if len(msg.ToolCalls) > 0 {
					toolCalled = true // 👈 标记工具已调用
					fmt.Printf("🔧 [Agent] ✅ 检测到工具调用：%+v\n", msg.ToolCalls)
				}

				lastContent = msg.Content
			}
		}
	}

	// 👇 最终日志
	if toolCalled {
		fmt.Printf("✅ [Agent] 工具调用成功，最终回复：%q\n", lastContent)
	} else {
		fmt.Printf("⚠️  [Agent] 未调用工具，直接回复：%q\n", lastContent)
	}

	return lastContent, nil
}

// QueryStream 流式查询（支持逐字回调）
func (a *AgentWrapper) QueryStream(ctx context.Context, query string, onToken func(string)) (string, error) {
	fmt.Printf("🔍 [Agent] 开始流式处理查询：%q\n", query)

	// 启用流式模式（通过回调函数实现）
	// a.runner.enableStreaming = true // 注释掉，可能不需要直接设置

	iter := a.runner.Query(ctx, query)

	var fullContent strings.Builder
	for {
		event, ok := iter.Next()
		if !ok {
			break
		}
		if event.Err != nil {
			fmt.Printf("❌ [Agent] Event 错误：%v\n", event.Err)
			return "", event.Err
		}

		if event.Output != nil && event.Output.MessageOutput != nil {
			msg, err := event.Output.MessageOutput.GetMessage()
			if err == nil && msg != nil && msg.Role == schema.Assistant {
				// 逐字回调
				if onToken != nil && msg.Content != "" {
					onToken(msg.Content)
				}
				fullContent.WriteString(msg.Content)
			}
		}
	}

	fmt.Printf("✅ [Agent] 流式完成，总内容：%d 字符\n", fullContent.Len())
	return fullContent.String(), nil
}
