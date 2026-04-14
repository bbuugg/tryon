package v1

import "github.com/gogf/gf/v2/frame/g"

// UploadImageReq 上传图片
type UploadImageReq struct {
	g.Meta    `path:"/api/image/upload" tags:"Image" method:"post" summary:"上传图片"`
	ImageType string `json:"imageType" v:"required|in:model,garment#图片类型不能为空|图片类型非法" dc:"图片类型：model/garment"`
	Title     string `json:"title" v:"required#图片标题不能为空" dc:"图片标题"`
	Description string `json:"description" dc:"图片描述"`
	IsPublic   int `json:"isPublic" v:"in:0,1#公开状态非法" dc:"是否公开：0否/1是，默认1"`
	PointsCost int `json:"pointsCost" v:"min:0#积分价格不能为负" dc:"使用所需积分，0=免费"`
}

type UploadImageRes struct {
	ImageNo    string `json:"imageNo"`
	ImageType  string `json:"imageType"`
	Title      string `json:"title"`
	FileName   string `json:"fileName"`
	FileUrl    string `json:"fileUrl"`
	IsPublic   int    `json:"isPublic"`
	PointsCost int    `json:"pointsCost"`
}

// ListPublicImagesReq 获取公开图片列表（供他人选择使用）
type ListPublicImagesReq struct {
	g.Meta    `path:"/api/image/public/list" tags:"Image" method:"get" summary:"获取公开图片列表"`
	ImageType string `json:"imageType" v:"required|in:model,garment#图片类型不能为空|图片类型非法" dc:"图片类型：model/garment"`
	Page      int    `json:"page" d:"1" v:"min:1#页码最小为1" dc:"页码"`
	PageSize  int    `json:"pageSize" d:"20" v:"min:1|max:100#每页数量最小为1|每页数量最大为100" dc:"每页数量"`
}

type ListPublicImagesRes struct {
	List  []*ImageItemDTO `json:"list"`
	Total int            `json:"total"`
	Page  int            `json:"page"`
}

// ListMyImagesReq 获取我的图片列表
type ListMyImagesReq struct {
	g.Meta    `path:"/api/image/my/list" tags:"Image" method:"get" summary:"获取我的图片列表"`
	ImageType string `json:"imageType" dc:"图片类型过滤：model/garment，不传则全部"`
	Page      int    `json:"page" d:"1" v:"min:1#页码最小为1" dc:"页码"`
	PageSize  int    `json:"pageSize" d:"20" v:"min:1|max:100#每页数量最小为1|每页数量最大为100" dc:"每页数量"`
}

type ListMyImagesRes struct {
	List  []*ImageItemDTO `json:"list"`
	Total int            `json:"total"`
	Page  int            `json:"page"`
}

// DeleteMyImageReq 删除我的图片
type DeleteMyImageReq struct {
	g.Meta  `path:"/api/image/my/delete" tags:"Image" method:"post" summary:"删除我的图片"`
	ImageNo string `json:"imageNo" v:"required#图片编号不能为空" dc:"图片编号"`
}

type DeleteMyImageRes struct{}

// UpdateMyImageReq 更新我的图片信息
type UpdateMyImageReq struct {
	g.Meta      `path:"/api/image/my/update" tags:"Image" method:"post" summary:"更新图片信息"`
	ImageNo     string `json:"imageNo" v:"required#图片编号不能为空" dc:"图片编号"`
	Title       string `json:"title" dc:"图片标题"`
	Description string `json:"description" dc:"图片描述"`
	IsPublic    *int `json:"isPublic" v:"in:0,1#公开状态非法" dc:"是否公开：0否/1是"`
	PointsCost  *int `json:"pointsCost" v:"min:0#积分价格不能为负" dc:"使用所需积分，0=免费"`
}

type UpdateMyImageRes struct{}

// ImageItemDTO 图片列表项
type ImageItemDTO struct {
	ImageNo     string `json:"imageNo"`
	UserId      string `json:"userId"`
	ImageType   string `json:"imageType"`
	Title       string `json:"title"`
	Description string `json:"description"`
	FileName    string `json:"fileName"`
	FileUrl     string `json:"fileUrl"`
	IsPublic    int    `json:"isPublic"`
	UseCount    int    `json:"useCount"`
	PointsCost  int    `json:"pointsCost"`
	CreatedAt   string `json:"createdAt"`
}
