// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// AiWorkflowEdge is the golang structure of table ai_workflow_edge for DAO operations like Where/Data.
type AiWorkflowEdge struct {
	g.Meta        `orm:"table:ai_workflow_edge, do:true"`
	Id            any         // 主键ID
	WorkflowId    any         // 工作流ID
	EdgeKey       any         // 边标识
	SourceTaskKey any         // 前置任务键
	TargetTaskKey any         // 后置任务键
	SortOrder     any         // 排序值
	CreatedAt     *gtime.Time // 创建时间
	UpdatedAt     *gtime.Time // 更新时间
	DeletedAt     *gtime.Time // 删除时间
}
