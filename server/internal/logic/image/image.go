package image

import (
	"context"
	"server/internal/dao"
	"server/internal/dto"
	"server/internal/service"
)

func init() {
	service.RegisterImage(&sImage{})
}

type sImage struct{}

func New() *sImage {
	return &sImage{}
}

var _ service.IImage = (*sImage)(nil)

func (s *sImage) DeleteMyImage(ctx context.Context, in dto.UserImageDeleteInput) (out *dto.UserImageDeleteOutput, err error) {
	_, err = dao.UserImage.Ctx(ctx).Where(dao.UserImage.Columns().ImageNo, in.ImageNo).Where(dao.UserImage.Columns().UserId, in.UserId).Delete()
	return &dto.UserImageDeleteOutput{}, err
}

func (s *sImage) UpdateMyImage(ctx context.Context, in dto.UserImageUpdateInput) (out *dto.UserImageUpdateOutput, err error) {
	update := map[string]interface{}{}
	if in.Title != "" {
		update[dao.UserImage.Columns().Title] = in.Title
	}
	if in.Description != "" {
		update[dao.UserImage.Columns().Description] = in.Description
	}
	if in.IsPublic != nil {
		update[dao.UserImage.Columns().IsPublic] = *in.IsPublic
	}
	if in.PointsCost != nil {
		update[dao.UserImage.Columns().PointsCost] = *in.PointsCost
	}
	if len(update) == 0 {
		return &dto.UserImageUpdateOutput{}, nil
	}
	_, err = dao.UserImage.Ctx(ctx).Where(dao.UserImage.Columns().ImageNo, in.ImageNo).Where(dao.UserImage.Columns().UserId, in.UserId).Update(update)
	return &dto.UserImageUpdateOutput{}, err
}
