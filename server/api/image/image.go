// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package image

import (
	"context"

	"server/api/image/v1"
)

type IImageV1 interface {
	UploadImage(ctx context.Context, req *v1.UploadImageReq) (res *v1.UploadImageRes, err error)
	ListPublicImages(ctx context.Context, req *v1.ListPublicImagesReq) (res *v1.ListPublicImagesRes, err error)
	ListMyImages(ctx context.Context, req *v1.ListMyImagesReq) (res *v1.ListMyImagesRes, err error)
	DeleteMyImage(ctx context.Context, req *v1.DeleteMyImageReq) (res *v1.DeleteMyImageRes, err error)
	UpdateMyImage(ctx context.Context, req *v1.UpdateMyImageReq) (res *v1.UpdateMyImageRes, err error)
}
