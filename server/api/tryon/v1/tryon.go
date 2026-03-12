package v1

import "github.com/gogf/gf/v2/frame/g"

type UploadFileReq struct {
	g.Meta    `path:"/api/try-on/file/upload" tags:"TryOn" method:"post" summary:"上传AI试衣素材图片"`
	AssetType string `json:"assetType" v:"required|in:model,garment,result#素材类型不能为空|素材类型非法" dc:"素材类型：model/garment/result"`
}

type UploadFileRes struct {
	AssetType string `json:"assetType"`
	FileName  string `json:"fileName"`
	FileUrl   string `json:"fileUrl"`
}

type GetProviderOptionsReq struct {
	g.Meta `path:"/api/try-on/provider/options" tags:"TryOn" method:"get" summary:"获取AI服务商与模型选项"`
}

type GetProviderOptionsRes struct {
	List []*TryOnProviderOptionDTO `json:"list"`
}

type GetProviderManageListReq struct {
	g.Meta `path:"/api/try-on/provider/manage/list" tags:"TryOn" method:"get" summary:"获取AI服务商管理列表"`
}

type GetProviderManageListRes struct {
	List []*TryOnProviderManageItemDTO `json:"list"`
}

type SaveProviderReq struct {
	g.Meta       `path:"/api/try-on/provider/manage/save" tags:"TryOn" method:"post" summary:"保存AI服务商"`
	Id           int64  `json:"id" dc:"服务商ID，新增时不传"`
	ProviderKey  string `json:"providerKey" v:"required#服务商标识不能为空" dc:"服务商标识，例如 openai"`
	AdapterKey   string `json:"adapterKey" v:"required#适配器标识不能为空" dc:"适配器标识，例如 openai"`
	ProviderName string `json:"providerName" v:"required#服务商名称不能为空" dc:"服务商名称"`
	Description  string `json:"description" dc:"服务商描述"`
	Status       int    `json:"status" v:"required|in:0,1#服务商状态不能为空|服务商状态非法" dc:"状态：0禁用/1启用"`
	Sort         int    `json:"sort" dc:"排序值，越小越靠前"`
	ConfigJson   string `json:"configJson" dc:"扩展配置JSON"`
}

type SaveProviderRes struct {
	Id int64 `json:"id"`
}

type DeleteProviderReq struct {
	g.Meta `path:"/api/try-on/provider/manage/delete" tags:"TryOn" method:"post" summary:"删除AI服务商"`
	Id     int64 `json:"id" v:"required#服务商ID不能为空" dc:"服务商ID"`
}

type DeleteProviderRes struct {
	Id int64 `json:"id"`
}

type GetModelManageListReq struct {
	g.Meta     `path:"/api/try-on/model/manage/list" tags:"TryOn" method:"get" summary:"获取AI模型管理列表"`
	ProviderId int64 `json:"providerId" dc:"按服务商ID过滤"`
}

type GetModelManageListRes struct {
	List []*TryOnModelManageItemDTO `json:"list"`
}

type SaveModelReq struct {
	g.Meta      `path:"/api/try-on/model/manage/save" tags:"TryOn" method:"post" summary:"保存AI模型"`
	Id          int64  `json:"id" dc:"模型ID，新增时不传"`
	ProviderId  int64  `json:"providerId" v:"required#服务商ID不能为空" dc:"服务商ID"`
	ModelKey    string `json:"modelKey" v:"required#模型标识不能为空" dc:"模型标识，例如 v3"`
	ModelName   string `json:"modelName" v:"required#模型名称不能为空" dc:"模型名称"`
	Description string `json:"description" dc:"模型描述"`
	Capability  string `json:"capability" dc:"能力类型，例如 image-edit"`
	Status      int    `json:"status" v:"required|in:0,1#模型状态不能为空|模型状态非法" dc:"状态：0禁用/1启用"`
	IsDefault   int    `json:"isDefault" v:"required|in:0,1#默认状态不能为空|默认状态非法" dc:"是否默认模型：0否/1是"`
	Sort        int    `json:"sort" dc:"排序值，越小越靠前"`
	ConfigJson  string `json:"configJson" dc:"扩展配置JSON"`
}

type SaveModelRes struct {
	Id int64 `json:"id"`
}

type DeleteModelReq struct {
	g.Meta `path:"/api/try-on/model/manage/delete" tags:"TryOn" method:"post" summary:"删除AI模型"`
	Id     int64 `json:"id" v:"required#模型ID不能为空" dc:"模型ID"`
}

type DeleteModelRes struct {
	Id int64 `json:"id"`
}

type GetUserManageListReq struct {
	g.Meta   `path:"/api/try-on/user/manage/list" tags:"TryOn" method:"get" summary:"获取用户管理列表"`
	Search   string `json:"search" dc:"姓名/邮箱搜索"`
	Page     int    `json:"page" dc:"页码，默认1"`
	PageSize int    `json:"pageSize" dc:"分页大小，默认12"`
}

type GetUserManageListRes struct {
	List     []*TryOnUserManageItemDTO `json:"list"`
	Total    int                       `json:"total"`
	Page     int                       `json:"page"`
	PageSize int                       `json:"pageSize"`
}

type UpdateUserDisabledReq struct {
	g.Meta     `path:"/api/try-on/user/manage/disable" tags:"TryOn" method:"post" summary:"更新用户禁用状态"`
	UserUuid   string `json:"userUuid" v:"required#用户UUID不能为空" dc:"用户 UUID"`
	IsDisabled int    `json:"isDisabled" v:"required|in:0,1#禁用状态不能为空|禁用状态非法" dc:"是否禁用：0否/1是"`
}

type UpdateUserDisabledRes struct {
	UserUuid   string `json:"userUuid"`
	IsDisabled bool   `json:"isDisabled"`
}

type UpdateUserPointsReq struct {
	g.Meta   `path:"/api/try-on/user/manage/points/update" tags:"TryOn" method:"post" summary:"更新用户积分"`
	UserUuid string `json:"userUuid" v:"required#用户UUID不能为空" dc:"用户 UUID"`
	Points   int64  `json:"points" dc:"修改后的积分余额，必须大于等于0"`
}

type UpdateUserPointsRes struct {
	UserUuid string `json:"userUuid"`
	Points   int64  `json:"points"`
}

type GetTaskManageListReq struct {
	g.Meta   `path:"/api/try-on/task/manage/list" tags:"TryOn" method:"get" summary:"分页查询管理端试衣任务"`
	Status   string `json:"status" dc:"任务状态过滤"`
	Search   string `json:"search" dc:"用户姓名/邮箱/任务编号搜索"`
	Page     int    `json:"page" dc:"页码，默认1"`
	PageSize int    `json:"pageSize" dc:"分页大小，默认12"`
}

type GetTaskManageListRes struct {
	List     []*TryOnTaskManageItemDTO `json:"list"`
	Total    int                       `json:"total"`
	Page     int                       `json:"page"`
	PageSize int                       `json:"pageSize"`
}

type DeleteManageTaskReq struct {
	g.Meta `path:"/api/try-on/task/manage/delete" tags:"TryOn" method:"post" summary:"删除管理端试衣任务"`
	TaskNo string `json:"taskNo" v:"required#任务编号不能为空" dc:"任务编号"`
}

type DeleteManageTaskRes struct {
	TaskNo string `json:"taskNo"`
}

type DeleteTaskReq struct {
	g.Meta `path:"/api/try-on/task/delete" tags:"TryOn" method:"post" summary:"删除当前用户的AI试衣任务"`
	TaskNo string `json:"taskNo" v:"required#任务编号不能为空" dc:"任务编号"`
}

type DeleteTaskRes struct {
	TaskNo string `json:"taskNo"`
}

type CreateTaskReq struct {
	g.Meta           `path:"/api/try-on/task/create" tags:"TryOn" method:"post" summary:"创建AI试衣任务"`
	Prompt           string `json:"prompt" v:"required#提示词不能为空" dc:"试衣提示词"`
	ProviderKey      string `json:"providerKey" dc:"服务商标识，例如 openai"`
	ModelKey         string `json:"modelKey" dc:"模型标识，例如 v3"`
	GarmentType      string `json:"garmentType" v:"required#服装类型不能为空" dc:"服装类型：tops/outerwear/dress/bottoms/accessories"`
	FitPriority      string `json:"fitPriority" v:"required#试衣策略不能为空" dc:"试衣策略：fidelity/balanced/stylized"`
	Strength         int    `json:"strength" v:"required#服装强度不能为空" dc:"服装保留强度，0-100"`
	ModelImageName   string `json:"modelImageName" dc:"模特图文件名"`
	ModelImageUrl    string `json:"modelImageUrl" v:"required#模特图地址不能为空" dc:"模特图地址"`
	ModelImageNo     string `json:"modelImageNo" dc:"使用他人模特图的 imageNo，使用公共图库时传入"`
	GarmentImageName string `json:"garmentImageName" dc:"服饰图文件名"`
	GarmentImageUrl  string `json:"garmentImageUrl" v:"required#服饰图地址不能为空" dc:"服饰图地址"`
}

type CreateTaskRes struct {
	TaskNo string `json:"taskNo"`
	Status string `json:"status"`
}

type GetTaskDetailReq struct {
	g.Meta `path:"/api/try-on/task/detail" tags:"TryOn" method:"get" summary:"获取AI试衣任务详情"`
	TaskNo string `json:"taskNo" v:"required#任务编号不能为空" dc:"任务编号"`
}

type GetTaskDetailRes struct {
	TaskNo           string           `json:"taskNo"`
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
	IsPublic         bool             `json:"isPublic"`
	FinishedAt       string           `json:"finishedAt"`
	CreatedAt        string           `json:"createdAt"`
	UpdatedAt        string           `json:"updatedAt"`
	QueuePosition    int              `json:"queuePosition"`
	AheadCount       int              `json:"aheadCount"`
	Assets           []*TryOnAssetDTO `json:"assets"`
}

type GetPublicTaskDetailReq struct {
	g.Meta `path:"/api/try-on/task/public/detail" tags:"TryOn" method:"get" summary:"获取公开分享的AI试衣任务详情"`
	TaskNo string `json:"taskNo" v:"required#任务编号不能为空" dc:"任务编号"`
}

type GetPublicTaskDetailRes struct {
	TaskNo           string           `json:"taskNo"`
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
	IsPublic         bool             `json:"isPublic"`
	FinishedAt       string           `json:"finishedAt"`
	CreatedAt        string           `json:"createdAt"`
	UpdatedAt        string           `json:"updatedAt"`
	QueuePosition    int              `json:"queuePosition"`
	AheadCount       int              `json:"aheadCount"`
	Assets           []*TryOnAssetDTO `json:"assets"`
}

type GetPublicTaskListReq struct {
	g.Meta   `path:"/api/try-on/task/public/list" tags:"TryOn" method:"get" summary:"分页查询公开分享的AI试衣任务"`
	Page     int `json:"page" dc:"页码，默认1"`
	PageSize int `json:"pageSize" dc:"分页大小，默认6"`
}

type GetPublicTaskListRes struct {
	List     []*TryOnTaskListItem `json:"list"`
	Total    int                  `json:"total"`
	Page     int                  `json:"page"`
	PageSize int                  `json:"pageSize"`
}

type UpdateTaskPublicReq struct {
	g.Meta   `path:"/api/try-on/task/public/update" tags:"TryOn" method:"post" summary:"更新AI试衣任务公开分享状态"`
	TaskNo   string `json:"taskNo" v:"required#任务编号不能为空" dc:"任务编号"`
	IsPublic int    `json:"isPublic" v:"required|in:0,1#公开状态不能为空|公开状态非法" dc:"是否公开：0否/1是"`
}

type UpdateTaskPublicRes struct {
	TaskNo   string `json:"taskNo"`
	IsPublic bool   `json:"isPublic"`
}

type GetTaskListReq struct {
	g.Meta   `path:"/api/try-on/task/list" tags:"TryOn" method:"get" summary:"分页查询AI试衣任务"`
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

type GetMyWalletLedgerListReq struct {
	g.Meta   `path:"/api/try-on/wallet/ledger/my/list" tags:"TryOn" method:"get" summary:"分页查询当前登录用户积分流水"`
	Page     int `json:"page" dc:"页码，默认1"`
	PageSize int `json:"pageSize" dc:"分页大小，默认10"`
}

type GetMyWalletLedgerListRes struct {
	List     []*TryOnWalletLedgerItemDTO `json:"list"`
	Total    int                         `json:"total"`
	Page     int                         `json:"page"`
	PageSize int                         `json:"pageSize"`
}

type CallbackTaskReq struct {
	g.Meta          `path:"/api/try-on/task/callback" tags:"TryOn" method:"post" summary:"回写AI试衣任务结果"`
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

type TryOnProviderManageItemDTO struct {
	Id           int64  `json:"id"`
	ProviderKey  string `json:"providerKey"`
	AdapterKey   string `json:"adapterKey"`
	ProviderName string `json:"providerName"`
	Description  string `json:"description"`
	Status       int    `json:"status"`
	Sort         int    `json:"sort"`
	ConfigJson   string `json:"configJson"`
	HasAdapter   bool   `json:"hasAdapter"`
}

type TryOnModelOptionDTO struct {
	ModelKey    string `json:"modelKey"`
	Label       string `json:"label"`
	Description string `json:"description"`
}

type TryOnModelManageItemDTO struct {
	Id           int64  `json:"id"`
	ProviderId   int64  `json:"providerId"`
	ProviderKey  string `json:"providerKey"`
	ProviderName string `json:"providerName"`
	ModelKey     string `json:"modelKey"`
	ModelName    string `json:"modelName"`
	Description  string `json:"description"`
	Capability   string `json:"capability"`
	Status       int    `json:"status"`
	IsDefault    int    `json:"isDefault"`
	Sort         int    `json:"sort"`
	ConfigJson   string `json:"configJson"`
}

type TryOnUserManageItemDTO struct {
	Uuid       string `json:"uuid"`
	Name       string `json:"name"`
	Email      string `json:"email"`
	Avatar     string `json:"avatar"`
	IsDisabled bool   `json:"isDisabled"`
	Points     int64  `json:"points"`
	TaskCount  int    `json:"taskCount"`
	CreatedAt  string `json:"createdAt"`
	UpdatedAt  string `json:"updatedAt"`
}

type TryOnWalletLedgerItemDTO struct {
	OrderNo       string `json:"orderNo"`
	ChangeType    string `json:"changeType"`
	Direction     string `json:"direction"`
	Amount        int64  `json:"amount"`
	BalanceBefore int64  `json:"balanceBefore"`
	BalanceAfter  int64  `json:"balanceAfter"`
	BizType       string `json:"bizType"`
	BizId         string `json:"bizId"`
	CreatedAt     string `json:"createdAt"`
}

type TryOnTaskManageUserDTO struct {
	Uuid       string `json:"uuid"`
	Name       string `json:"name"`
	Email      string `json:"email"`
	Avatar     string `json:"avatar"`
	IsDisabled bool   `json:"isDisabled"`
}

type TryOnTaskManageItemDTO struct {
	TaskNo           string                  `json:"taskNo"`
	Status           string                  `json:"status"`
	Prompt           string                  `json:"prompt"`
	ProviderKey      string                  `json:"providerKey"`
	ModelKey         string                  `json:"modelKey"`
	GarmentType      string                  `json:"garmentType"`
	FitPriority      string                  `json:"fitPriority"`
	Strength         int                     `json:"strength"`
	ModelImageName   string                  `json:"modelImageName"`
	ModelImageUrl    string                  `json:"modelImageUrl"`
	GarmentImageName string                  `json:"garmentImageName"`
	GarmentImageUrl  string                  `json:"garmentImageUrl"`
	ResultImageName  string                  `json:"resultImageName"`
	ResultImageUrl   string                  `json:"resultImageUrl"`
	ResultSummary    string                  `json:"resultSummary"`
	FailReason       string                  `json:"failReason"`
	FinishedAt       string                  `json:"finishedAt"`
	CreatedAt        string                  `json:"createdAt"`
	UpdatedAt        string                  `json:"updatedAt"`
	User             *TryOnTaskManageUserDTO `json:"user"`
}

type TryOnTaskListItem struct {
	TaskNo           string `json:"taskNo"`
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
	IsPublic         bool   `json:"isPublic"`
	FinishedAt       string `json:"finishedAt"`
	CreatedAt        string `json:"createdAt"`
	UpdatedAt        string `json:"updatedAt"`
}
