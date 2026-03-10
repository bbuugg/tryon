// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// AiWorkflow is the golang structure of table ai_workflow for DAO operations like Where/Data.
type AiWorkflow struct {
	g.Meta      `orm:"table:ai_workflow, do:true"`
	Id          any         // 主键ID
	WorkflowNo  any         // 工作流编号
	UserId      any         // 用户 UUID
	Name        any         // 工作流名称
	Description any         // 工作流描述
	Category    any         // 工作流分类
	Status      any         // 工作流状态：draft/enabled/disabled
	CreatedAt   *gtime.Time // 创建时间
	UpdatedAt   *gtime.Time // 更新时间
	DeletedAt   *gtime.Time // 删除时间
}
