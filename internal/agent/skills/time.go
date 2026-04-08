package skills

import (
	"context"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
)

// TimeInput 时间查询工具的输入参数
type TimeInput struct {
	Format string `json:"format" jsonschema_description:"时间格式，例如：2006-01-02 15:04:05 或 timestamp"`
}

// TimeOutput 时间查询工具的输出结果
type TimeOutput struct {
	CurrentTime string `json:"current_time" jsonschema_description:"当前时间"`
	Timezone    string `json:"timezone" jsonschema_description:"时区"`
}

// NewTimeTool 创建时间查询工具
func NewTimeTool() tool.InvokableTool {
	timeTool, err := utils.InferTool(
		"get_current_time",
		"获取当前时间。当用户询问时间、日期、星期几时使用此工具。",
		func(ctx context.Context, input *TimeInput) (output *TimeOutput, err error) {
			// 默认格式
			format := input.Format
			if format == "" {
				format = "2006-01-02 15:04:05"
			}

			// 特殊格式处理
			if format == "timestamp" {
				return &TimeOutput{
					CurrentTime: time.Now().Format("2006-01-02 15:04:05"),
					Timezone:    "Asia/Shanghai",
				}, nil
			}

			return &TimeOutput{
				CurrentTime: time.Now().Format(format),
				Timezone:    "Asia/Shanghai",
			}, nil
		},
	)
	if err != nil {
		panic("failed to create time tool: " + err.Error())
	}

	return timeTool
}
