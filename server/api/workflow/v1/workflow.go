package v1

import "github.com/gogf/gf/v2/frame/g"

type WorkflowModelOptionDTO struct {
	ModelKey    string `json:"modelKey"`
	Label       string `json:"label"`
	Description string `json:"description"`
}

type WorkflowProviderOptionDTO struct {
	ProviderKey string                    `json:"providerKey"`
	Label       string                    `json:"label"`
	Description string                    `json:"description"`
	Models      []*WorkflowModelOptionDTO `json:"models"`
}

type WorkflowAssetDTO struct {
	AssetType string `json:"assetType"`
	FileName  string `json:"fileName"`
	FileUrl   string `json:"fileUrl"`
}

type WorkflowRunTaskDTO struct {
	TaskKey             string   `json:"taskKey"`
	DisplayName         string   `json:"displayName"`
	Binding             string   `json:"binding"`
	TaskType            string   `json:"taskType"`
	Status              string   `json:"status"`
	SortOrder           int      `json:"sortOrder"`
	PredecessorTaskKeys []string `json:"predecessorTaskKeys"`
	SuccessorTaskKeys   []string `json:"successorTaskKeys"`
	TryOnTaskNo         string   `json:"tryOnTaskNo"`
}

type UploadFileReq struct {
	g.Meta    `path:"/api/workflow/file/upload" tags:"Workflow" method:"post" summary:"上传工作流素材图片"`
	AssetType string `json:"assetType" v:"required|in:model,garment,input#素材类型不能为空|素材类型非法" dc:"素材类型：model/garment/input"`
}

type UploadFileRes struct {
	AssetType string `json:"assetType"`
	FileName  string `json:"fileName"`
	FileUrl   string `json:"fileUrl"`
}

type GetProviderOptionsReq struct {
	g.Meta `path:"/api/workflow/provider/options" tags:"Workflow" method:"get" summary:"获取工作流AI服务商与模型选项"`
}

type GetProviderOptionsRes struct {
	List []*WorkflowProviderOptionDTO `json:"list"`
}

type SaveDefinitionReq struct {
	g.Meta               `path:"/api/workflow/definition/save" tags:"Workflow" method:"post" summary:"保存工作流定义"`
	WorkflowNo           string `json:"workflowNo"`
	Name                 string `json:"name" v:"required#工作流名称不能为空"`
	Description          string `json:"description"`
	Category             string `json:"category"`
	WorkflowSnapshotJson string `json:"workflowSnapshotJson" v:"required#工作流快照不能为空"`
	CompiledPlanJson     string `json:"compiledPlanJson" v:"required#执行计划不能为空"`
}

type SaveDefinitionRes struct {
	WorkflowNo string `json:"workflowNo"`
}

type CreateRunReq struct {
	g.Meta               `path:"/api/workflow/run/create" tags:"Workflow" method:"post" summary:"创建工作流运行"`
	WorkflowNo           string `json:"workflowNo" v:"required#工作流编号不能为空"`
	Prompt               string `json:"prompt" v:"required#提示词不能为空"`
	ProviderKey          string `json:"providerKey"`
	ModelKey             string `json:"modelKey"`
	GarmentType          string `json:"garmentType" v:"required#服装类型不能为空"`
	FitPriority          string `json:"fitPriority" v:"required#试衣策略不能为空"`
	Strength             int    `json:"strength" v:"required#服装强度不能为空"`
	ModelImageName       string `json:"modelImageName"`
	ModelImageUrl        string `json:"modelImageUrl" v:"required#模特图地址不能为空"`
	GarmentImageName     string `json:"garmentImageName"`
	GarmentImageUrl      string `json:"garmentImageUrl" v:"required#服饰图地址不能为空"`
	WorkflowSnapshotJson string `json:"workflowSnapshotJson" v:"required#工作流快照不能为空"`
	CompiledPlanJson     string `json:"compiledPlanJson" v:"required#执行计划不能为空"`
}

type CreateRunRes struct {
	WorkflowNo  string `json:"workflowNo"`
	TaskNo      string `json:"taskNo"`
	Status      string `json:"status"`
	TryOnTaskNo string `json:"tryOnTaskNo"`
}

type CreateTaskReq struct {
	g.Meta               `path:"/api/workflow/task/create" tags:"Workflow" method:"post" summary:"创建工作流试衣任务"`
	Prompt               string `json:"prompt" v:"required#提示词不能为空"`
	ProviderKey          string `json:"providerKey"`
	ModelKey             string `json:"modelKey"`
	GarmentType          string `json:"garmentType" v:"required#服装类型不能为空"`
	FitPriority          string `json:"fitPriority" v:"required#试衣策略不能为空"`
	Strength             int    `json:"strength" v:"required#服装强度不能为空"`
	ModelImageName       string `json:"modelImageName"`
	ModelImageUrl        string `json:"modelImageUrl" v:"required#模特图地址不能为空"`
	GarmentImageName     string `json:"garmentImageName"`
	GarmentImageUrl      string `json:"garmentImageUrl" v:"required#服饰图地址不能为空"`
	WorkflowSnapshotJson string `json:"workflowSnapshotJson" v:"required#工作流快照不能为空"`
	CompiledPlanJson     string `json:"compiledPlanJson" v:"required#执行计划不能为空"`
}

type CreateTaskRes struct {
	WorkflowNo  string `json:"workflowNo"`
	TaskNo      string `json:"taskNo"`
	Status      string `json:"status"`
	TryOnTaskNo string `json:"tryOnTaskNo"`
}

type GetRunDetailReq struct {
	g.Meta `path:"/api/workflow/run/detail" tags:"Workflow" method:"get" summary:"获取工作流运行详情"`
	TaskNo string `json:"taskNo" v:"required#任务编号不能为空"`
}

type GetRunDetailRes struct {
	TaskNo               string                `json:"taskNo"`
	WorkflowNo           string                `json:"workflowNo"`
	WorkflowName         string                `json:"workflowName"`
	TryOnTaskNo          string                `json:"tryOnTaskNo"`
	Status               string                `json:"status"`
	Prompt               string                `json:"prompt"`
	ProviderKey          string                `json:"providerKey"`
	ModelKey             string                `json:"modelKey"`
	GarmentType          string                `json:"garmentType"`
	FitPriority          string                `json:"fitPriority"`
	Strength             int                   `json:"strength"`
	ModelImageName       string                `json:"modelImageName"`
	ModelImageUrl        string                `json:"modelImageUrl"`
	GarmentImageName     string                `json:"garmentImageName"`
	GarmentImageUrl      string                `json:"garmentImageUrl"`
	ResultImageName      string                `json:"resultImageName"`
	ResultImageUrl       string                `json:"resultImageUrl"`
	ResultSummary        string                `json:"resultSummary"`
	FailReason           string                `json:"failReason"`
	IsPublic             bool                  `json:"isPublic"`
	FinishedAt           string                `json:"finishedAt"`
	CreatedAt            string                `json:"createdAt"`
	UpdatedAt            string                `json:"updatedAt"`
	QueuePosition        int                   `json:"queuePosition"`
	AheadCount           int                   `json:"aheadCount"`
	Assets               []*WorkflowAssetDTO   `json:"assets"`
	WorkflowSnapshotJson string                `json:"workflowSnapshotJson"`
	CompiledPlanJson     string                `json:"compiledPlanJson"`
	RunTasks             []*WorkflowRunTaskDTO `json:"runTasks"`
}

type GetTaskDetailReq struct {
	g.Meta `path:"/api/workflow/task/detail" tags:"Workflow" method:"get" summary:"获取工作流试衣任务详情"`
	TaskNo string `json:"taskNo" v:"required#任务编号不能为空"`
}

type GetTaskDetailRes struct {
	TaskNo               string                `json:"taskNo"`
	WorkflowNo           string                `json:"workflowNo"`
	WorkflowName         string                `json:"workflowName"`
	TryOnTaskNo          string                `json:"tryOnTaskNo"`
	Status               string                `json:"status"`
	Prompt               string                `json:"prompt"`
	ProviderKey          string                `json:"providerKey"`
	ModelKey             string                `json:"modelKey"`
	GarmentType          string                `json:"garmentType"`
	FitPriority          string                `json:"fitPriority"`
	Strength             int                   `json:"strength"`
	ModelImageName       string                `json:"modelImageName"`
	ModelImageUrl        string                `json:"modelImageUrl"`
	GarmentImageName     string                `json:"garmentImageName"`
	GarmentImageUrl      string                `json:"garmentImageUrl"`
	ResultImageName      string                `json:"resultImageName"`
	ResultImageUrl       string                `json:"resultImageUrl"`
	ResultSummary        string                `json:"resultSummary"`
	FailReason           string                `json:"failReason"`
	IsPublic             bool                  `json:"isPublic"`
	FinishedAt           string                `json:"finishedAt"`
	CreatedAt            string                `json:"createdAt"`
	UpdatedAt            string                `json:"updatedAt"`
	QueuePosition        int                   `json:"queuePosition"`
	AheadCount           int                   `json:"aheadCount"`
	Assets               []*WorkflowAssetDTO   `json:"assets"`
	WorkflowSnapshotJson string                `json:"workflowSnapshotJson"`
	CompiledPlanJson     string                `json:"compiledPlanJson"`
	RunTasks             []*WorkflowRunTaskDTO `json:"runTasks"`
}

type GetPublicRunDetailReq struct {
	g.Meta `path:"/api/workflow/run/public/detail" tags:"Workflow" method:"get" summary:"获取公开分享的工作流运行详情"`
	TaskNo string `json:"taskNo" v:"required#任务编号不能为空"`
}

type GetPublicRunDetailRes struct {
	TaskNo               string                `json:"taskNo"`
	WorkflowNo           string                `json:"workflowNo"`
	WorkflowName         string                `json:"workflowName"`
	TryOnTaskNo          string                `json:"tryOnTaskNo"`
	Status               string                `json:"status"`
	Prompt               string                `json:"prompt"`
	ProviderKey          string                `json:"providerKey"`
	ModelKey             string                `json:"modelKey"`
	GarmentType          string                `json:"garmentType"`
	FitPriority          string                `json:"fitPriority"`
	Strength             int                   `json:"strength"`
	ModelImageName       string                `json:"modelImageName"`
	ModelImageUrl        string                `json:"modelImageUrl"`
	GarmentImageName     string                `json:"garmentImageName"`
	GarmentImageUrl      string                `json:"garmentImageUrl"`
	ResultImageName      string                `json:"resultImageName"`
	ResultImageUrl       string                `json:"resultImageUrl"`
	ResultSummary        string                `json:"resultSummary"`
	FailReason           string                `json:"failReason"`
	IsPublic             bool                  `json:"isPublic"`
	FinishedAt           string                `json:"finishedAt"`
	CreatedAt            string                `json:"createdAt"`
	UpdatedAt            string                `json:"updatedAt"`
	QueuePosition        int                   `json:"queuePosition"`
	AheadCount           int                   `json:"aheadCount"`
	Assets               []*WorkflowAssetDTO   `json:"assets"`
	WorkflowSnapshotJson string                `json:"workflowSnapshotJson"`
	CompiledPlanJson     string                `json:"compiledPlanJson"`
	RunTasks             []*WorkflowRunTaskDTO `json:"runTasks"`
}

type GetPublicTaskDetailReq struct {
	g.Meta `path:"/api/workflow/task/public/detail" tags:"Workflow" method:"get" summary:"获取公开分享的工作流试衣任务详情"`
	TaskNo string `json:"taskNo" v:"required#任务编号不能为空"`
}

type GetPublicTaskDetailRes struct {
	TaskNo               string                `json:"taskNo"`
	WorkflowNo           string                `json:"workflowNo"`
	WorkflowName         string                `json:"workflowName"`
	TryOnTaskNo          string                `json:"tryOnTaskNo"`
	Status               string                `json:"status"`
	Prompt               string                `json:"prompt"`
	ProviderKey          string                `json:"providerKey"`
	ModelKey             string                `json:"modelKey"`
	GarmentType          string                `json:"garmentType"`
	FitPriority          string                `json:"fitPriority"`
	Strength             int                   `json:"strength"`
	ModelImageName       string                `json:"modelImageName"`
	ModelImageUrl        string                `json:"modelImageUrl"`
	GarmentImageName     string                `json:"garmentImageName"`
	GarmentImageUrl      string                `json:"garmentImageUrl"`
	ResultImageName      string                `json:"resultImageName"`
	ResultImageUrl       string                `json:"resultImageUrl"`
	ResultSummary        string                `json:"resultSummary"`
	FailReason           string                `json:"failReason"`
	IsPublic             bool                  `json:"isPublic"`
	FinishedAt           string                `json:"finishedAt"`
	CreatedAt            string                `json:"createdAt"`
	UpdatedAt            string                `json:"updatedAt"`
	QueuePosition        int                   `json:"queuePosition"`
	AheadCount           int                   `json:"aheadCount"`
	Assets               []*WorkflowAssetDTO   `json:"assets"`
	WorkflowSnapshotJson string                `json:"workflowSnapshotJson"`
	CompiledPlanJson     string                `json:"compiledPlanJson"`
	RunTasks             []*WorkflowRunTaskDTO `json:"runTasks"`
}
