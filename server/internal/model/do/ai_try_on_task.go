// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// AiTryOnTask is the golang structure of table ai_try_on_task for DAO operations like Where/Data.
type AiTryOnTask struct {
	g.Meta           `orm:"table:ai_try_on_task, do:true"`
	Id               any         // 主键ID
	TaskNo           any         // 任务编号
	UserId           any         // 用户 UUID
	Status           any         // 任务状态：pending/processing/succeeded/failed
	Prompt           any         // 试衣提示词
	ProviderKey      any         // 服务商标识
	ModelKey         any         // 模型标识
	GarmentType      any         // 服装类型
	FitPriority      any         // 试衣优先策略
	Strength         any         // 服装保留强度，范围0-100
	ModelImageName   any         // 模特图文件名
	ModelImageUrl    any         // 模特图地址
	ModelImageNo     any         // 使用的他人模特图编号，空=自己上传
	GarmentImageName any         // 服饰图文件名
	GarmentImageUrl  any         // 服饰图地址
	ResultImageName  any         // 结果图文件名
	ResultImageUrl   any         // 结果图地址
	ResultSummary    any         // 结果摘要
	FailReason       any         // 失败原因
	IsPublic         any         // 是否公开分享：0否/1是
	FinishedAt       *gtime.Time // 完成时间
	CreatedAt        *gtime.Time // 创建时间
	UpdatedAt        *gtime.Time // 更新时间
	DeletedAt        *gtime.Time // 删除时间
}
