package service

import (
	"context"
	"server/internal/dto"
)

type IImage interface {
	UploadImage(ctx context.Context, in dto.UserImageUploadInput) (out *dto.UserImageUploadOutput, err error)
	ListPublicImages(ctx context.Context, in dto.UserImageListInput) (out *dto.UserImageListOutput, err error)
	ListMyImages(ctx context.Context, in dto.UserImageListInput) (out *dto.UserImageListOutput, err error)
	DeleteMyImage(ctx context.Context, in dto.UserImageDeleteInput) (out *dto.UserImageDeleteOutput, err error)
	UpdateMyImage(ctx context.Context, in dto.UserImageUpdateInput) (out *dto.UserImageUpdateOutput, err error)
}

var localImage IImage

func Image() IImage {
	if localImage == nil {
		panic("implement not found for interface IImage, forgot register?")
	}
	return localImage
}

func RegisterImage(i IImage) {
	localImage = i
}
