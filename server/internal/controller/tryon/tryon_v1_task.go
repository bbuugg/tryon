package tryon

import (
	"context"
	"server/internal/dto"

	v1 "server/api/tryon/v1"
	"server/internal/service"
	"server/utility/authctx"
)

func (c *ControllerV1) UploadFile(ctx context.Context, req *v1.UploadFileReq) (res *v1.UploadFileRes, err error) {
	out, err := service.TryOn().UploadFile(ctx, dto.TryOnUploadFileInput{AssetType: req.AssetType})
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
	return &v1.GetProviderOptionsRes{List: buildProviderOptionDTOs(out.List)}, nil
}

func (c *ControllerV1) GetProviderManageList(ctx context.Context, req *v1.GetProviderManageListReq) (res *v1.GetProviderManageListRes, err error) {
	out, err := service.TryOn().GetProviderManageList(ctx, dto.TryOnProviderManageListInput{})
	if err != nil {
		return nil, err
	}

	list := make([]*v1.TryOnProviderManageItemDTO, 0, len(out.List))
	for _, item := range out.List {
		list = append(list, &v1.TryOnProviderManageItemDTO{
			Id:           item.Id,
			ProviderKey:  item.ProviderKey,
			AdapterKey:   item.AdapterKey,
			ProviderName: item.ProviderName,
			Description:  item.Description,
			Status:       item.Status,
			Sort:         item.Sort,
			ConfigJson:   item.ConfigJson,
			HasAdapter:   item.HasAdapter,
		})
	}

	return &v1.GetProviderManageListRes{List: list}, nil
}

func (c *ControllerV1) SaveProvider(ctx context.Context, req *v1.SaveProviderReq) (res *v1.SaveProviderRes, err error) {
	out, err := service.TryOn().SaveProvider(ctx, dto.TryOnProviderSaveInput{
		Id:           req.Id,
		ProviderKey:  req.ProviderKey,
		AdapterKey:   req.AdapterKey,
		ProviderName: req.ProviderName,
		Description:  req.Description,
		Status:       req.Status,
		Sort:         req.Sort,
		ConfigJson:   req.ConfigJson,
	})
	if err != nil {
		return nil, err
	}
	return &v1.SaveProviderRes{Id: out.Id}, nil
}

func (c *ControllerV1) DeleteProvider(ctx context.Context, req *v1.DeleteProviderReq) (res *v1.DeleteProviderRes, err error) {
	out, err := service.TryOn().DeleteProvider(ctx, dto.TryOnProviderDeleteInput{Id: req.Id})
	if err != nil {
		return nil, err
	}
	return &v1.DeleteProviderRes{Id: out.Id}, nil
}

func (c *ControllerV1) GetModelManageList(ctx context.Context, req *v1.GetModelManageListReq) (res *v1.GetModelManageListRes, err error) {
	out, err := service.TryOn().GetModelManageList(ctx, dto.TryOnModelManageListInput{ProviderId: req.ProviderId})
	if err != nil {
		return nil, err
	}

	list := make([]*v1.TryOnModelManageItemDTO, 0, len(out.List))
	for _, item := range out.List {
		list = append(list, &v1.TryOnModelManageItemDTO{
			Id:           item.Id,
			ProviderId:   item.ProviderId,
			ProviderKey:  item.ProviderKey,
			ProviderName: item.ProviderName,
			ModelKey:     item.ModelKey,
			ModelName:    item.ModelName,
			Description:  item.Description,
			Capability:   item.Capability,
			Status:       item.Status,
			IsDefault:    item.IsDefault,
			Sort:         item.Sort,
			ConfigJson:   item.ConfigJson,
		})
	}

	return &v1.GetModelManageListRes{List: list}, nil
}

func (c *ControllerV1) SaveModel(ctx context.Context, req *v1.SaveModelReq) (res *v1.SaveModelRes, err error) {
	out, err := service.TryOn().SaveModel(ctx, dto.TryOnModelSaveInput{
		Id:          req.Id,
		ProviderId:  req.ProviderId,
		ModelKey:    req.ModelKey,
		ModelName:   req.ModelName,
		Description: req.Description,
		Capability:  req.Capability,
		Status:      req.Status,
		IsDefault:   req.IsDefault,
		Sort:        req.Sort,
		ConfigJson:  req.ConfigJson,
	})
	if err != nil {
		return nil, err
	}
	return &v1.SaveModelRes{Id: out.Id}, nil
}

func (c *ControllerV1) DeleteModel(ctx context.Context, req *v1.DeleteModelReq) (res *v1.DeleteModelRes, err error) {
	out, err := service.TryOn().DeleteModel(ctx, dto.TryOnModelDeleteInput{Id: req.Id})
	if err != nil {
		return nil, err
	}
	return &v1.DeleteModelRes{Id: out.Id}, nil
}

func (c *ControllerV1) CreateTask(ctx context.Context, req *v1.CreateTaskReq) (res *v1.CreateTaskRes, err error) {
	userUuid := authctx.GetUserUuid(ctx)

	out, err := service.TryOn().CreateTask(ctx, dto.TryOnTaskCreateInput{
		UserUuid:         userUuid,
		Prompt:           req.Prompt,
		ProviderKey:      req.ProviderKey,
		ModelKey:         req.ModelKey,
		GarmentType:      req.GarmentType,
		FitPriority:      req.FitPriority,
		Strength:         req.Strength,
		ModelImageName:   req.ModelImageName,
		ModelImageUrl:    req.ModelImageUrl,
		ModelImageNo:     req.ModelImageNo,
		GarmentImageName: req.GarmentImageName,
		GarmentImageUrl:  req.GarmentImageUrl,
	})
	if err != nil {
		return nil, err
	}
	return &v1.CreateTaskRes{TaskNo: out.TaskNo, Status: out.Status}, nil
}

func (c *ControllerV1) DeleteTask(ctx context.Context, req *v1.DeleteTaskReq) (res *v1.DeleteTaskRes, err error) {
	userUuid := authctx.GetUserUuid(ctx)

	out, err := service.TryOn().DeleteTask(ctx, dto.TryOnTaskDeleteInput{TaskNo: req.TaskNo, UserUuid: userUuid})
	if err != nil {
		return nil, err
	}
	return &v1.DeleteTaskRes{TaskNo: out.TaskNo}, nil
}

func (c *ControllerV1) GetTaskDetail(ctx context.Context, req *v1.GetTaskDetailReq) (res *v1.GetTaskDetailRes, err error) {
	userUuid := authctx.GetUserUuid(ctx)

	out, err := service.TryOn().GetTaskDetail(ctx, dto.TryOnTaskDetailInput{TaskNo: req.TaskNo, UserUuid: userUuid})
	if err != nil {
		return nil, err
	}
	return buildTaskDetailRes(out), nil
}

func (c *ControllerV1) GetPublicTaskDetail(ctx context.Context, req *v1.GetPublicTaskDetailReq) (res *v1.GetPublicTaskDetailRes, err error) {
	out, err := service.TryOn().GetPublicTaskDetail(ctx, dto.TryOnPublicTaskDetailInput{TaskNo: req.TaskNo})
	if err != nil {
		return nil, err
	}
	return buildPublicTaskDetailRes(out), nil
}

func (c *ControllerV1) GetPublicTaskList(ctx context.Context, req *v1.GetPublicTaskListReq) (res *v1.GetPublicTaskListRes, err error) {
	out, err := service.TryOn().GetPublicTaskList(ctx, dto.TryOnPublicTaskListInput{Page: req.Page, PageSize: req.PageSize})
	if err != nil {
		return nil, err
	}
	return &v1.GetPublicTaskListRes{
		List:     buildTaskListResItems(out.List),
		Total:    out.Total,
		Page:     out.Page,
		PageSize: out.PageSize,
	}, nil
}

func (c *ControllerV1) UpdateTaskPublic(ctx context.Context, req *v1.UpdateTaskPublicReq) (res *v1.UpdateTaskPublicRes, err error) {
	userUuid := authctx.GetUserUuid(ctx)

	out, err := service.TryOn().UpdateTaskPublic(ctx, dto.TryOnUpdateTaskPublicInput{
		TaskNo:   req.TaskNo,
		UserUuid: userUuid,
		IsPublic: req.IsPublic == 1,
	})
	if err != nil {
		return nil, err
	}
	return &v1.UpdateTaskPublicRes{TaskNo: out.TaskNo, IsPublic: out.IsPublic}, nil
}

func (c *ControllerV1) GetTaskList(ctx context.Context, req *v1.GetTaskListReq) (res *v1.GetTaskListRes, err error) {
	userUuid := authctx.GetUserUuid(ctx)

	out, err := service.TryOn().GetTaskList(ctx, dto.TryOnTaskListInput{
		UserUuid: userUuid,
		Status:   req.Status,
		Page:     req.Page,
		PageSize: req.PageSize,
	})
	if err != nil {
		return nil, err
	}

	return &v1.GetTaskListRes{List: buildTaskListResItems(out.List), Total: out.Total, Page: out.Page, PageSize: out.PageSize}, nil
}

func (c *ControllerV1) GetMyWalletLedgerList(ctx context.Context, req *v1.GetMyWalletLedgerListReq) (res *v1.GetMyWalletLedgerListRes, err error) {
	userUuid := authctx.GetUserUuid(ctx)

	out, err := service.TryOn().GetMyWalletLedgerList(ctx, dto.TryOnWalletLedgerListInput{
		UserUuid: userUuid,
		Page:     req.Page,
		PageSize: req.PageSize,
	})
	if err != nil {
		return nil, err
	}

	return &v1.GetMyWalletLedgerListRes{
		List:     buildWalletLedgerResItems(out.List),
		Total:    out.Total,
		Page:     out.Page,
		PageSize: out.PageSize,
	}, nil
}

func (c *ControllerV1) CallbackTask(ctx context.Context, req *v1.CallbackTaskReq) (res *v1.CallbackTaskRes, err error) {
	out, err := service.TryOn().CallbackTask(ctx, dto.TryOnTaskCallbackInput{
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

func buildProviderOptionDTOs(items []*dto.TryOnProviderOptionOutput) []*v1.TryOnProviderOptionDTO {
	list := make([]*v1.TryOnProviderOptionDTO, 0, len(items))
	for _, item := range items {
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
	return list
}

func buildTaskDetailAssets(items []*dto.TryOnTaskAssetOutput) []*v1.TryOnAssetDTO {
	assets := make([]*v1.TryOnAssetDTO, 0, len(items))
	for _, item := range items {
		assets = append(assets, &v1.TryOnAssetDTO{
			AssetType: item.AssetType,
			FileName:  item.FileName,
			FileUrl:   item.FileUrl,
		})
	}
	return assets
}

func buildTaskListResItems(items []*dto.TryOnTaskListItemOutput) []*v1.TryOnTaskListItem {
	list := make([]*v1.TryOnTaskListItem, 0, len(items))
	for _, item := range items {
		list = append(list, &v1.TryOnTaskListItem{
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
			IsPublic:         item.IsPublic,
			FinishedAt:       item.FinishedAt,
			CreatedAt:        item.CreatedAt,
			UpdatedAt:        item.UpdatedAt,
		})
	}
	return list
}

func buildWalletLedgerResItems(items []*dto.TryOnWalletLedgerItemOutput) []*v1.TryOnWalletLedgerItemDTO {
	list := make([]*v1.TryOnWalletLedgerItemDTO, 0, len(items))
	for _, item := range items {
		list = append(list, &v1.TryOnWalletLedgerItemDTO{
			OrderNo:       item.OrderNo,
			ChangeType:    item.ChangeType,
			Direction:     item.Direction,
			Amount:        item.Amount,
			BalanceBefore: item.BalanceBefore,
			BalanceAfter:  item.BalanceAfter,
			BizType:       item.BizType,
			BizId:         item.BizId,
			CreatedAt:     item.CreatedAt,
		})
	}
	return list
}

func buildTaskDetailRes(out *dto.TryOnTaskDetailOutput) *v1.GetTaskDetailRes {
	return &v1.GetTaskDetailRes{
		TaskNo:           out.TaskNo,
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
		IsPublic:         out.IsPublic,
		FinishedAt:       out.FinishedAt,
		CreatedAt:        out.CreatedAt,
		UpdatedAt:        out.UpdatedAt,
		QueuePosition:    out.QueuePosition,
		AheadCount:       out.AheadCount,
		Assets:           buildTaskDetailAssets(out.Assets),
	}
}

func buildPublicTaskDetailRes(out *dto.TryOnTaskDetailOutput) *v1.GetPublicTaskDetailRes {
	return &v1.GetPublicTaskDetailRes{
		TaskNo:           out.TaskNo,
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
		IsPublic:         out.IsPublic,
		FinishedAt:       out.FinishedAt,
		CreatedAt:        out.CreatedAt,
		UpdatedAt:        out.UpdatedAt,
		QueuePosition:    out.QueuePosition,
		AheadCount:       out.AheadCount,
		Assets:           buildTaskDetailAssets(out.Assets),
	}
}
