package v1

import "github.com/gogf/gf/v2/frame/g"

type UploadFileReq struct {
	g.Meta    `path:"/try-on/file/upload" tags:"TryOn" method:"post" summary:"上传AI试衣素材图片"`
	AssetType string `json:"assetType" v:"required|in:model,garment,result#素材类型不能为空|素材类型非法" dc:"素材类型：model/garment/result"`
}

type UploadFileRes struct {
	AssetType string `json:"assetType"`
	FileName  string `json:"fileName"`
	FileUrl   string `json:"fileUrl"`
}

type GetProviderOptionsReq struct {
	g.Meta `path:"/try-on/provider/options" tags:"TryOn" method:"get" summary:"获取AI服务商与模型选项"`
}

type GetProviderOptionsRes struct {
	List []*TryOnProviderOptionDTO `json:"list"`
}

type CreateTaskReq struct {
	g.Meta           `path:"/try-on/task/create" tags:"TryOn" method:"post" summary:"创建AI试衣任务"`
	UserId           int64  `json:"userId" dc:"用户ID，当前未接鉴权时可选传"`
	Prompt           string `json:"prompt" v:"required#提示词不能为空" dc:"试衣提示词"`
	ProviderKey      string `json:"providerKey" dc:"服务商标识，例如 openai"`
	ModelKey         string `json:"modelKey" dc:"模型标识，例如 v3"`
	GarmentType      string `json:"garmentType" v:"required#服装类型不能为空" dc:"服装类型：tops/outerwear/dress/bottoms"`
	FitPriority      string `json:"fitPriority" v:"required#试衣策略不能为空" dc:"试衣策略：fidelity/balanced/stylized"`
	Strength         int    `json:"strength" v:"required#服装强度不能为空" dc:"服装保留强度，0-100"`
	ModelImageName   string `json:"modelImageName" dc:"模特图文件名"`
	ModelImageUrl    string `json:"modelImageUrl" v:"required#模特图地址不能为空" dc:"模特图地址"`
	GarmentImageName string `json:"garmentImageName" dc:"服装图文件名"`
	GarmentImageUrl  string `json:"garmentImageUrl" v:"required#服装图地址不能为空" dc:"服装图地址"`
}

type CreateTaskRes struct {
	TaskId int64  `json:"taskId"`
	TaskNo string `json:"taskNo"`
	Status string `json:"status"`
}

type GetTaskDetailReq struct {
	g.Meta `path:"/try-on/task/detail" tags:"TryOn" method:"get" summary:"获取AI试衣任务详情"`
	TaskId int64 `json:"taskId" v:"required#任务ID不能为空" dc:"任务ID"`
}

type GetTaskDetailRes struct {
	TaskId           int64            `json:"taskId"`
	TaskNo           string           `json:"taskNo"`
	UserId           int64            `json:"userId"`
	Status           string           `json:"status"`
	Prompt           string           `json:"prompt"`
	ProviderKey      string           `json:"providerKey"`
	ModelKey         string           `json:"modelKey"`
	GarmentType      string           `json:"garmentType"`
	FitPriority      string           `json:"fitPriority"`
	Strength         int              `json:"strength"`
	ModelImageName   string           `json:"modelImageName"`
	ModelImageUrl    string           `json:"modelImageUrl"`
	GarmentImageName string           `json:"garmentImageName"`
	GarmentImageUrl  string           `json:"garmentImageUrl"`
	ResultImageName  string           `json:"resultImageName"`
	ResultImageUrl   string           `json:"resultImageUrl"`
	ResultSummary    string           `json:"resultSummary"`
	FailReason       string           `json:"failReason"`
	FinishedAt       string           `json:"finishedAt"`
	CreatedAt        string           `json:"createdAt"`
	UpdatedAt        string           `json:"updatedAt"`
	Assets           []*TryOnAssetDTO `json:"assets"`
}

type GetTaskListReq struct {
	g.Meta   `path:"/try-on/task/list" tags:"TryOn" method:"get" summary:"分页查询AI试衣任务"`
	UserId   int64  `json:"userId" dc:"用户ID"`
	Status   string `json:"status" dc:"任务状态过滤"`
	Page     int    `json:"page" dc:"页码，默认1"`
	PageSize int    `json:"pageSize" dc:"分页大小，默认10"`
}

type GetTaskListRes struct {
	List     []*TryOnTaskListItem `json:"list"`
	Total    int                  `json:"total"`
	Page     int                  `json:"page"`
	PageSize int                  `json:"pageSize"`
}

type CallbackTaskReq struct {
	g.Meta          `path:"/try-on/task/callback" tags:"TryOn" method:"post" summary:"回写AI试衣任务结果"`
	TaskId          int64  `json:"taskId" v:"required#任务ID不能为空" dc:"任务ID"`
	Status          string `json:"status" v:"required#任务状态不能为空" dc:"任务状态：processing/succeeded/failed"`
	ResultImageName string `json:"resultImageName" dc:"结果图文件名"`
	ResultImageUrl  string `json:"resultImageUrl" dc:"结果图地址"`
	ResultSummary   string `json:"resultSummary" dc:"结果摘要"`
	FailReason      string `json:"failReason" dc:"失败原因"`
}

type CallbackTaskRes struct {
	TaskId int64  `json:"taskId"`
	Status string `json:"status"`
}

type TryOnAssetDTO struct {
	AssetType string `json:"assetType"`
	FileName  string `json:"fileName"`
	FileUrl   string `json:"fileUrl"`
}

type TryOnProviderOptionDTO struct {
	ProviderKey string                 `json:"providerKey"`
	Label       string                 `json:"label"`
	Description string                 `json:"description"`
	Models      []*TryOnModelOptionDTO `json:"models"`
}

type TryOnModelOptionDTO struct {
	ModelKey    string `json:"modelKey"`
	Label       string `json:"label"`
	Description string `json:"description"`
}

type TryOnTaskListItem struct {
	TaskId           int64  `json:"taskId"`
	TaskNo           string `json:"taskNo"`
	UserId           int64  `json:"userId"`
	Status           string `json:"status"`
	Prompt           string `json:"prompt"`
	ProviderKey      string `json:"providerKey"`
	ModelKey         string `json:"modelKey"`
	GarmentType      string `json:"garmentType"`
	FitPriority      string `json:"fitPriority"`
	Strength         int    `json:"strength"`
	ModelImageName   string `json:"modelImageName"`
	ModelImageUrl    string `json:"modelImageUrl"`
	GarmentImageName string `json:"garmentImageName"`
	GarmentImageUrl  string `json:"garmentImageUrl"`
	ResultImageName  string `json:"resultImageName"`
	ResultImageUrl   string `json:"resultImageUrl"`
	ResultSummary    string `json:"resultSummary"`
	FailReason       string `json:"failReason"`
	FinishedAt       string `json:"finishedAt"`
	CreatedAt        string `json:"createdAt"`
	UpdatedAt        string `json:"updatedAt"`
}
