// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// AiWorkflow is the golang structure for table ai_workflow.
type AiWorkflow struct {
	Id          uint64      `json:"id"          orm:"id"          description:"主键ID"`                         // 主键ID
	WorkflowNo  string      `json:"workflowNo"  orm:"workflow_no" description:"工作流编号"`                        // 工作流编号
	UserId      string      `json:"userId"      orm:"user_id"     description:"用户 UUID"`                      // 用户 UUID
	Name        string      `json:"name"        orm:"name"        description:"工作流名称"`                        // 工作流名称
	Description string      `json:"description" orm:"description" description:"工作流描述"`                        // 工作流描述
	Category    string      `json:"category"    orm:"category"    description:"工作流分类"`                        // 工作流分类
	Status      string      `json:"status"      orm:"status"      description:"工作流状态：draft/enabled/disabled"` // 工作流状态：draft/enabled/disabled
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"  description:"创建时间"`                         // 创建时间
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"  description:"更新时间"`                         // 更新时间
	DeletedAt   *gtime.Time `json:"deletedAt"   orm:"deleted_at"  description:"删除时间"`                         // 删除时间
}
