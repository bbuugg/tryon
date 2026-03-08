package tryon

import (
	"context"
	"strings"

	v1 "server/api/tryon/v1"
	"server/internal/dto"
	"server/internal/service"
)

func (c *ControllerV1) GetUserManageList(ctx context.Context, req *v1.GetUserManageListReq) (res *v1.GetUserManageListRes, err error) {
	out, err := service.TryOn().GetUserManageList(ctx, dto.TryOnUserManageListInput{
		Search:   req.Search,
		Page:     req.Page,
		PageSize: req.PageSize,
	})
	if err != nil {
		return nil, err
	}

	list := make([]*v1.TryOnUserManageItemDTO, 0, len(out.List))
	for _, item := range out.List {
		list = append(list, &v1.TryOnUserManageItemDTO{
			Uuid:       item.Uuid,
			Name:       item.Name,
			Email:      item.Email,
			Avatar:     item.Avatar,
			IsDisabled: item.IsDisabled,
			Points:     item.Points,
			TaskCount:  item.TaskCount,
			CreatedAt:  item.CreatedAt,
			UpdatedAt:  item.UpdatedAt,
		})
	}

	return &v1.GetUserManageListRes{
		List:     list,
		Total:    out.Total,
		Page:     out.Page,
		PageSize: out.PageSize,
	}, nil
}

func (c *ControllerV1) UpdateUserDisabled(ctx context.Context, req *v1.UpdateUserDisabledReq) (res *v1.UpdateUserDisabledRes, err error) {
	out, err := service.TryOn().UpdateUserDisabled(ctx, dto.TryOnUpdateUserDisabledInput{
		UserUuid:   strings.TrimSpace(req.UserUuid),
		IsDisabled: req.IsDisabled,
	})
	if err != nil {
		return nil, err
	}

	return &v1.UpdateUserDisabledRes{UserUuid: out.UserUuid, IsDisabled: out.IsDisabled}, nil
}

func (c *ControllerV1) UpdateUserPoints(ctx context.Context, req *v1.UpdateUserPointsReq) (res *v1.UpdateUserPointsRes, err error) {
	out, err := service.TryOn().UpdateUserPoints(ctx, dto.TryOnUpdateUserPointsInput{
		UserUuid: strings.TrimSpace(req.UserUuid),
		Points:   req.Points,
	})
	if err != nil {
		return nil, err
	}

	return &v1.UpdateUserPointsRes{UserUuid: out.UserUuid, Points: out.Points}, nil
}

func (c *ControllerV1) GetTaskManageList(ctx context.Context, req *v1.GetTaskManageListReq) (res *v1.GetTaskManageListRes, err error) {
	out, err := service.TryOn().GetTaskManageList(ctx, dto.TryOnTaskManageListInput{
		Status:   req.Status,
		Search:   req.Search,
		Page:     req.Page,
		PageSize: req.PageSize,
	})
	if err != nil {
		return nil, err
	}

	list := make([]*v1.TryOnTaskManageItemDTO, 0, len(out.List))
	for _, item := range out.List {
		var user *v1.TryOnTaskManageUserDTO
		if item.User != nil {
			user = &v1.TryOnTaskManageUserDTO{
				Uuid:       item.User.Uuid,
				Name:       item.User.Name,
				Email:      item.User.Email,
				Avatar:     item.User.Avatar,
				IsDisabled: item.User.IsDisabled,
			}
		}

		list = append(list, &v1.TryOnTaskManageItemDTO{
			TaskNo:           item.TaskNo,
			Status:           item.Status,
			Prompt:           item.Prompt,
			ProviderKey:      item.ProviderKey,
			ModelKey:         item.ModelKey,
			GarmentType:      item.GarmentType,
			FitPriority:      item.FitPriority,
			Strength:         item.Strength,
			ModelImageName:   item.ModelImageName,
			ModelImageUrl:    item.ModelImageUrl,
			GarmentImageName: item.GarmentImageName,
			GarmentImageUrl:  item.GarmentImageUrl,
			ResultImageName:  item.ResultImageName,
			ResultImageUrl:   item.ResultImageUrl,
			ResultSummary:    item.ResultSummary,
			FailReason:       item.FailReason,
			FinishedAt:       item.FinishedAt,
			CreatedAt:        item.CreatedAt,
			UpdatedAt:        item.UpdatedAt,
			User:             user,
		})
	}

	return &v1.GetTaskManageListRes{List: list, Total: out.Total, Page: out.Page, PageSize: out.PageSize}, nil
}

func (c *ControllerV1) DeleteManageTask(ctx context.Context, req *v1.DeleteManageTaskReq) (res *v1.DeleteManageTaskRes, err error) {
	out, err := service.TryOn().DeleteManageTask(ctx, dto.TryOnTaskManageDeleteInput{TaskNo: strings.TrimSpace(req.TaskNo)})
	if err != nil {
		return nil, err
	}

	return &v1.DeleteManageTaskRes{TaskNo: out.TaskNo}, nil
}
