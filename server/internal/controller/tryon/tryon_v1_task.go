package tryon

import (
	"context"

	v1 "server/api/tryon/v1"
	"server/internal/model"
	"server/internal/service"
)

func (c *ControllerV1) UploadFile(ctx context.Context, req *v1.UploadFileReq) (res *v1.UploadFileRes, err error) {
	out, err := service.TryOn().UploadFile(ctx, model.TryOnUploadFileInput{AssetType: req.AssetType})
	if err != nil {
		return nil, err
	}
	return &v1.UploadFileRes{AssetType: out.AssetType, FileName: out.FileName, FileUrl: out.FileUrl}, nil
}

func (c *ControllerV1) GetProviderOptions(ctx context.Context, req *v1.GetProviderOptionsReq) (res *v1.GetProviderOptionsRes, err error) {
	out, err := service.TryOn().GetProviderOptions(ctx)
	if err != nil {
		return nil, err
	}

	list := make([]*v1.TryOnProviderOptionDTO, 0, len(out.List))
	for _, item := range out.List {
		models := make([]*v1.TryOnModelOptionDTO, 0, len(item.Models))
		for _, modelItem := range item.Models {
			models = append(models, &v1.TryOnModelOptionDTO{
				ModelKey:    modelItem.ModelKey,
				Label:       modelItem.Label,
				Description: modelItem.Description,
			})
		}

		list = append(list, &v1.TryOnProviderOptionDTO{
			ProviderKey: item.ProviderKey,
			Label:       item.Label,
			Description: item.Description,
			Models:      models,
		})
	}

	return &v1.GetProviderOptionsRes{List: list}, nil
}

func (c *ControllerV1) CreateTask(ctx context.Context, req *v1.CreateTaskReq) (res *v1.CreateTaskRes, err error) {
	out, err := service.TryOn().CreateTask(ctx, model.TryOnTaskCreateInput{
		UserId:           req.UserId,
		Prompt:           req.Prompt,
		ProviderKey:      req.ProviderKey,
		ModelKey:         req.ModelKey,
		GarmentType:      req.GarmentType,
		FitPriority:      req.FitPriority,
		Strength:         req.Strength,
		ModelImageName:   req.ModelImageName,
		ModelImageUrl:    req.ModelImageUrl,
		GarmentImageName: req.GarmentImageName,
		GarmentImageUrl:  req.GarmentImageUrl,
	})
	if err != nil {
		return nil, err
	}
	return &v1.CreateTaskRes{TaskId: out.TaskId, TaskNo: out.TaskNo, Status: out.Status}, nil
}

func (c *ControllerV1) GetTaskDetail(ctx context.Context, req *v1.GetTaskDetailReq) (res *v1.GetTaskDetailRes, err error) {
	out, err := service.TryOn().GetTaskDetail(ctx, model.TryOnTaskDetailInput{TaskId: req.TaskId})
	if err != nil {
		return nil, err
	}

	assets := make([]*v1.TryOnAssetDTO, 0, len(out.Assets))
	for _, item := range out.Assets {
		assets = append(assets, &v1.TryOnAssetDTO{
			AssetType: item.AssetType,
			FileName:  item.FileName,
			FileUrl:   item.FileUrl,
		})
	}

	return &v1.GetTaskDetailRes{
		TaskId:           out.TaskId,
		TaskNo:           out.TaskNo,
		UserId:           out.UserId,
		Status:           out.Status,
		Prompt:           out.Prompt,
		ProviderKey:      out.ProviderKey,
		ModelKey:         out.ModelKey,
		GarmentType:      out.GarmentType,
		FitPriority:      out.FitPriority,
		Strength:         out.Strength,
		ModelImageName:   out.ModelImageName,
		ModelImageUrl:    out.ModelImageUrl,
		GarmentImageName: out.GarmentImageName,
		GarmentImageUrl:  out.GarmentImageUrl,
		ResultImageName:  out.ResultImageName,
		ResultImageUrl:   out.ResultImageUrl,
		ResultSummary:    out.ResultSummary,
		FailReason:       out.FailReason,
		FinishedAt:       out.FinishedAt,
		CreatedAt:        out.CreatedAt,
		UpdatedAt:        out.UpdatedAt,
		Assets:           assets,
	}, nil
}

func (c *ControllerV1) GetTaskList(ctx context.Context, req *v1.GetTaskListReq) (res *v1.GetTaskListRes, err error) {
	out, err := service.TryOn().GetTaskList(ctx, model.TryOnTaskListInput{
		UserId:   req.UserId,
		Status:   req.Status,
		Page:     req.Page,
		PageSize: req.PageSize,
	})
	if err != nil {
		return nil, err
	}

	list := make([]*v1.TryOnTaskListItem, 0, len(out.List))
	for _, item := range out.List {
		list = append(list, &v1.TryOnTaskListItem{
			TaskId:           item.TaskId,
			TaskNo:           item.TaskNo,
			UserId:           item.UserId,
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
		})
	}

	return &v1.GetTaskListRes{List: list, Total: out.Total, Page: out.Page, PageSize: out.PageSize}, nil
}

func (c *ControllerV1) CallbackTask(ctx context.Context, req *v1.CallbackTaskReq) (res *v1.CallbackTaskRes, err error) {
	out, err := service.TryOn().CallbackTask(ctx, model.TryOnTaskCallbackInput{
		TaskId:          req.TaskId,
		Status:          req.Status,
		ResultImageName: req.ResultImageName,
		ResultImageUrl:  req.ResultImageUrl,
		ResultSummary:   req.ResultSummary,
		FailReason:      req.FailReason,
	})
	if err != nil {
		return nil, err
	}
	return &v1.CallbackTaskRes{TaskId: out.TaskId, Status: out.Status}, nil
}
