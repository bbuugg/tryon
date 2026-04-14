package workflow

import (
	"context"
	"server/internal/dto"

	v1 "server/api/workflow/v1"
	"server/internal/service"
	"server/utility/authctx"
)

func (c *ControllerV1) UploadFile(ctx context.Context, req *v1.UploadFileReq) (res *v1.UploadFileRes, err error) {
	out, err := service.Workflow().UploadFile(ctx, dto.WorkflowUploadFileInput{AssetType: req.AssetType})
	if err != nil {
		return nil, err
	}
	return &v1.UploadFileRes{AssetType: out.AssetType, FileName: out.FileName, FileUrl: out.FileUrl}, nil
}

func (c *ControllerV1) GetProviderOptions(ctx context.Context, req *v1.GetProviderOptionsReq) (res *v1.GetProviderOptionsRes, err error) {
	out, err := service.Workflow().GetProviderOptions(ctx)
	if err != nil {
		return nil, err
	}
	return &v1.GetProviderOptionsRes{List: buildProviderOptionDTOs(out.List)}, nil
}

func (c *ControllerV1) SaveDefinition(ctx context.Context, req *v1.SaveDefinitionReq) (res *v1.SaveDefinitionRes, err error) {
	userUuid := authctx.GetUserUuid(ctx)
	out, err := service.Workflow().SaveDefinition(ctx, dto.WorkflowDefinitionSaveInput{
		UserUuid:             userUuid,
		WorkflowNo:           req.WorkflowNo,
		Name:                 req.Name,
		Description:          req.Description,
		Category:             req.Category,
		WorkflowSnapshotJson: req.WorkflowSnapshotJson,
		CompiledPlanJson:     req.CompiledPlanJson,
	})
	if err != nil {
		return nil, err
	}
	return &v1.SaveDefinitionRes{WorkflowNo: out.WorkflowNo}, nil
}

func (c *ControllerV1) CreateRun(ctx context.Context, req *v1.CreateRunReq) (res *v1.CreateRunRes, err error) {
	userUuid := authctx.GetUserUuid(ctx)
	out, err := service.Workflow().CreateRun(ctx, dto.WorkflowRunCreateInput{
		UserUuid:             userUuid,
		WorkflowNo:           req.WorkflowNo,
		Prompt:               req.Prompt,
		ProviderKey:          req.ProviderKey,
		ModelKey:             req.ModelKey,
		GarmentType:          req.GarmentType,
		FitPriority:          req.FitPriority,
		Strength:             req.Strength,
		ModelImageName:       req.ModelImageName,
		ModelImageUrl:        req.ModelImageUrl,
		GarmentImageName:     req.GarmentImageName,
		GarmentImageUrl:      req.GarmentImageUrl,
		WorkflowSnapshotJson: req.WorkflowSnapshotJson,
		CompiledPlanJson:     req.CompiledPlanJson,
	})
	if err != nil {
		return nil, err
	}
	return &v1.CreateRunRes{WorkflowNo: out.WorkflowNo, TaskNo: out.TaskNo, Status: out.Status, TryOnTaskNo: out.TryOnTaskNo}, nil
}

func (c *ControllerV1) CreateTask(ctx context.Context, req *v1.CreateTaskReq) (res *v1.CreateTaskRes, err error) {
	userUuid := authctx.GetUserUuid(ctx)
	out, err := service.Workflow().CreateTask(ctx, dto.WorkflowTaskCreateInput{
		UserUuid:             userUuid,
		Prompt:               req.Prompt,
		ProviderKey:          req.ProviderKey,
		ModelKey:             req.ModelKey,
		GarmentType:          req.GarmentType,
		FitPriority:          req.FitPriority,
		Strength:             req.Strength,
		ModelImageName:       req.ModelImageName,
		ModelImageUrl:        req.ModelImageUrl,
		GarmentImageName:     req.GarmentImageName,
		GarmentImageUrl:      req.GarmentImageUrl,
		WorkflowSnapshotJson: req.WorkflowSnapshotJson,
		CompiledPlanJson:     req.CompiledPlanJson,
	})
	if err != nil {
		return nil, err
	}
	return &v1.CreateTaskRes{WorkflowNo: out.WorkflowNo, TaskNo: out.TaskNo, Status: out.Status, TryOnTaskNo: out.TryOnTaskNo}, nil
}

func (c *ControllerV1) GetRunDetail(ctx context.Context, req *v1.GetRunDetailReq) (res *v1.GetRunDetailRes, err error) {
	userUuid := authctx.GetUserUuid(ctx)
	out, err := service.Workflow().GetRunDetail(ctx, dto.WorkflowRunDetailInput{TaskNo: req.TaskNo, UserUuid: userUuid})
	if err != nil {
		return nil, err
	}
	return buildRunDetailRes(out), nil
}

func (c *ControllerV1) GetPublicRunDetail(ctx context.Context, req *v1.GetPublicRunDetailReq) (res *v1.GetPublicRunDetailRes, err error) {
	out, err := service.Workflow().GetPublicRunDetail(ctx, dto.WorkflowPublicRunDetailInput{TaskNo: req.TaskNo})
	if err != nil {
		return nil, err
	}
	return buildPublicRunDetailRes(out), nil
}

func (c *ControllerV1) GetTaskDetail(ctx context.Context, req *v1.GetTaskDetailReq) (res *v1.GetTaskDetailRes, err error) {
	userUuid := authctx.GetUserUuid(ctx)
	out, err := service.Workflow().GetTaskDetail(ctx, dto.WorkflowTaskDetailInput{TaskNo: req.TaskNo, UserUuid: userUuid})
	if err != nil {
		return nil, err
	}
	return buildTaskDetailRes(out), nil
}

func (c *ControllerV1) GetPublicTaskDetail(ctx context.Context, req *v1.GetPublicTaskDetailReq) (res *v1.GetPublicTaskDetailRes, err error) {
	out, err := service.Workflow().GetPublicTaskDetail(ctx, dto.WorkflowPublicTaskDetailInput{TaskNo: req.TaskNo})
	if err != nil {
		return nil, err
	}
	return buildPublicTaskDetailRes(out), nil
}

func buildProviderOptionDTOs(items []*dto.TryOnProviderOptionOutput) []*v1.WorkflowProviderOptionDTO {
	list := make([]*v1.WorkflowProviderOptionDTO, 0, len(items))
	for _, item := range items {
		models := make([]*v1.WorkflowModelOptionDTO, 0, len(item.Models))
		for _, modelItem := range item.Models {
			models = append(models, &v1.WorkflowModelOptionDTO{
				ModelKey:    modelItem.ModelKey,
				Label:       modelItem.Label,
				Description: modelItem.Description,
			})
		}
		list = append(list, &v1.WorkflowProviderOptionDTO{
			ProviderKey: item.ProviderKey,
			Label:       item.Label,
			Description: item.Description,
			Models:      models,
		})
	}
	return list
}

func buildTaskDetailAssets(items []*dto.WorkflowTaskAssetOutput) []*v1.WorkflowAssetDTO {
	assets := make([]*v1.WorkflowAssetDTO, 0, len(items))
	for _, item := range items {
		assets = append(assets, &v1.WorkflowAssetDTO{
			AssetType: item.AssetType,
			FileName:  item.FileName,
			FileUrl:   item.FileUrl,
		})
	}
	return assets
}

func buildRunTaskDTOs(items []*dto.WorkflowRunTaskOutput) []*v1.WorkflowRunTaskDTO {
	list := make([]*v1.WorkflowRunTaskDTO, 0, len(items))
	for _, item := range items {
		list = append(list, &v1.WorkflowRunTaskDTO{
			TaskKey:             item.TaskKey,
			DisplayName:         item.DisplayName,
			Binding:             item.Binding,
			TaskType:            item.TaskType,
			Status:              item.Status,
			SortOrder:           item.SortOrder,
			PredecessorTaskKeys: item.PredecessorTaskKeys,
			SuccessorTaskKeys:   item.SuccessorTaskKeys,
			TryOnTaskNo:         item.TryOnTaskNo,
		})
	}
	return list
}

func buildRunDetailRes(out *dto.WorkflowRunDetailOutput) *v1.GetRunDetailRes {
	return &v1.GetRunDetailRes{
		TaskNo:               out.TaskNo,
		WorkflowNo:           out.WorkflowNo,
		WorkflowName:         out.WorkflowName,
		TryOnTaskNo:          out.TryOnTaskNo,
		Status:               out.Status,
		Prompt:               out.Prompt,
		ProviderKey:          out.ProviderKey,
		ModelKey:             out.ModelKey,
		GarmentType:          out.GarmentType,
		FitPriority:          out.FitPriority,
		Strength:             out.Strength,
		ModelImageName:       out.ModelImageName,
		ModelImageUrl:        out.ModelImageUrl,
		GarmentImageName:     out.GarmentImageName,
		GarmentImageUrl:      out.GarmentImageUrl,
		ResultImageName:      out.ResultImageName,
		ResultImageUrl:       out.ResultImageUrl,
		ResultSummary:        out.ResultSummary,
		FailReason:           out.FailReason,
		IsPublic:             out.IsPublic,
		FinishedAt:           out.FinishedAt,
		CreatedAt:            out.CreatedAt,
		UpdatedAt:            out.UpdatedAt,
		QueuePosition:        out.QueuePosition,
		AheadCount:           out.AheadCount,
		Assets:               buildTaskDetailAssets(out.Assets),
		WorkflowSnapshotJson: out.WorkflowSnapshotJson,
		CompiledPlanJson:     out.CompiledPlanJson,
		RunTasks:             buildRunTaskDTOs(out.RunTasks),
	}
}

func buildTaskDetailRes(out *dto.WorkflowTaskDetailOutput) *v1.GetTaskDetailRes {
	return &v1.GetTaskDetailRes{
		TaskNo:               out.TaskNo,
		WorkflowNo:           out.WorkflowNo,
		WorkflowName:         out.WorkflowName,
		TryOnTaskNo:          out.TryOnTaskNo,
		Status:               out.Status,
		Prompt:               out.Prompt,
		ProviderKey:          out.ProviderKey,
		ModelKey:             out.ModelKey,
		GarmentType:          out.GarmentType,
		FitPriority:          out.FitPriority,
		Strength:             out.Strength,
		ModelImageName:       out.ModelImageName,
		ModelImageUrl:        out.ModelImageUrl,
		GarmentImageName:     out.GarmentImageName,
		GarmentImageUrl:      out.GarmentImageUrl,
		ResultImageName:      out.ResultImageName,
		ResultImageUrl:       out.ResultImageUrl,
		ResultSummary:        out.ResultSummary,
		FailReason:           out.FailReason,
		IsPublic:             out.IsPublic,
		FinishedAt:           out.FinishedAt,
		CreatedAt:            out.CreatedAt,
		UpdatedAt:            out.UpdatedAt,
		QueuePosition:        out.QueuePosition,
		AheadCount:           out.AheadCount,
		Assets:               buildTaskDetailAssets(out.Assets),
		WorkflowSnapshotJson: out.WorkflowSnapshotJson,
		CompiledPlanJson:     out.CompiledPlanJson,
		RunTasks:             buildRunTaskDTOs(out.RunTasks),
	}
}

func buildPublicRunDetailRes(out *dto.WorkflowRunDetailOutput) *v1.GetPublicRunDetailRes {
	return &v1.GetPublicRunDetailRes{
		TaskNo:               out.TaskNo,
		WorkflowNo:           out.WorkflowNo,
		WorkflowName:         out.WorkflowName,
		TryOnTaskNo:          out.TryOnTaskNo,
		Status:               out.Status,
		Prompt:               out.Prompt,
		ProviderKey:          out.ProviderKey,
		ModelKey:             out.ModelKey,
		GarmentType:          out.GarmentType,
		FitPriority:          out.FitPriority,
		Strength:             out.Strength,
		ModelImageName:       out.ModelImageName,
		ModelImageUrl:        out.ModelImageUrl,
		GarmentImageName:     out.GarmentImageName,
		GarmentImageUrl:      out.GarmentImageUrl,
		ResultImageName:      out.ResultImageName,
		ResultImageUrl:       out.ResultImageUrl,
		ResultSummary:        out.ResultSummary,
		FailReason:           out.FailReason,
		IsPublic:             out.IsPublic,
		FinishedAt:           out.FinishedAt,
		CreatedAt:            out.CreatedAt,
		UpdatedAt:            out.UpdatedAt,
		QueuePosition:        out.QueuePosition,
		AheadCount:           out.AheadCount,
		Assets:               buildTaskDetailAssets(out.Assets),
		WorkflowSnapshotJson: out.WorkflowSnapshotJson,
		CompiledPlanJson:     out.CompiledPlanJson,
		RunTasks:             buildRunTaskDTOs(out.RunTasks),
	}
}

func buildPublicTaskDetailRes(out *dto.WorkflowTaskDetailOutput) *v1.GetPublicTaskDetailRes {
	return &v1.GetPublicTaskDetailRes{
		TaskNo:               out.TaskNo,
		WorkflowNo:           out.WorkflowNo,
		WorkflowName:         out.WorkflowName,
		TryOnTaskNo:          out.TryOnTaskNo,
		Status:               out.Status,
		Prompt:               out.Prompt,
		ProviderKey:          out.ProviderKey,
		ModelKey:             out.ModelKey,
		GarmentType:          out.GarmentType,
		FitPriority:          out.FitPriority,
		Strength:             out.Strength,
		ModelImageName:       out.ModelImageName,
		ModelImageUrl:        out.ModelImageUrl,
		GarmentImageName:     out.GarmentImageName,
		GarmentImageUrl:      out.GarmentImageUrl,
		ResultImageName:      out.ResultImageName,
		ResultImageUrl:       out.ResultImageUrl,
		ResultSummary:        out.ResultSummary,
		FailReason:           out.FailReason,
		IsPublic:             out.IsPublic,
		FinishedAt:           out.FinishedAt,
		CreatedAt:            out.CreatedAt,
		UpdatedAt:            out.UpdatedAt,
		QueuePosition:        out.QueuePosition,
		AheadCount:           out.AheadCount,
		Assets:               buildTaskDetailAssets(out.Assets),
		WorkflowSnapshotJson: out.WorkflowSnapshotJson,
		CompiledPlanJson:     out.CompiledPlanJson,
		RunTasks:             buildRunTaskDTOs(out.RunTasks),
	}
}
