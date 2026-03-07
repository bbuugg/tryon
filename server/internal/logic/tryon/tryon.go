package tryon

import (
	"context"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/grand"

	"server/internal/consts"
	"server/internal/dao"
	"server/internal/model"
	"server/internal/model/entity"
	"server/internal/service"
)

type sTryOn struct{}

func New() *sTryOn {
	return &sTryOn{}
}

func init() {
	service.RegisterTryOn(New())
}

func (s *sTryOn) GetProviderOptions(ctx context.Context) (out *model.TryOnProviderCatalogOutput, err error) {
	catalog, err := loadProviderCatalog(ctx)
	if err != nil {
		return nil, err
	}
	return buildProviderCatalogOutput(catalog), nil
}

func (s *sTryOn) CreateTask(ctx context.Context, in model.TryOnTaskCreateInput) (out *model.TryOnTaskCreateOutput, err error) {
	in.Prompt = strings.TrimSpace(in.Prompt)
	in.ProviderKey = strings.TrimSpace(in.ProviderKey)
	in.ModelKey = strings.TrimSpace(in.ModelKey)
	in.ModelImageName = strings.TrimSpace(in.ModelImageName)
	in.ModelImageUrl = strings.TrimSpace(in.ModelImageUrl)
	in.GarmentImageName = strings.TrimSpace(in.GarmentImageName)
	in.GarmentImageUrl = strings.TrimSpace(in.GarmentImageUrl)
	in.ProviderKey, in.ModelKey, err = normalizeCreateProviderSelection(ctx, in.ProviderKey, in.ModelKey)
	if err != nil {
		return nil, err
	}

	if err = validateCreateInput(ctx, in); err != nil {
		return nil, err
	}

	taskNo := generateTaskNo()
	now := gtime.Now()
	var taskId int64
	cols := dao.AiTryOnTask.Columns()
	assetCols := dao.AiTryOnAsset.Columns()

	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		insertId, err := tx.Model(dao.AiTryOnTask.Table()).Data(g.Map{
			cols.TaskNo:           taskNo,
			cols.UserId:           in.UserId,
			cols.Status:           consts.TryOnTaskStatusPending,
			cols.Prompt:           in.Prompt,
			cols.ProviderKey:      in.ProviderKey,
			cols.ModelKey:         in.ModelKey,
			cols.GarmentType:      in.GarmentType,
			cols.FitPriority:      in.FitPriority,
			cols.Strength:         in.Strength,
			cols.ModelImageName:   in.ModelImageName,
			cols.ModelImageUrl:    in.ModelImageUrl,
			cols.GarmentImageName: in.GarmentImageName,
			cols.GarmentImageUrl:  in.GarmentImageUrl,
			cols.CreatedAt:        now,
			cols.UpdatedAt:        now,
		}).InsertAndGetId()
		if err != nil {
			return err
		}
		taskId = insertId

		_, err = tx.Model(dao.AiTryOnAsset.Table()).Data([]g.Map{
			{
				assetCols.TaskId:    taskId,
				assetCols.AssetType: consts.TryOnAssetTypeModel,
				assetCols.FileName:  in.ModelImageName,
				assetCols.FileUrl:   in.ModelImageUrl,
				assetCols.Sort:      1,
				assetCols.CreatedAt: now,
				assetCols.UpdatedAt: now,
			},
			{
				assetCols.TaskId:    taskId,
				assetCols.AssetType: consts.TryOnAssetTypeGarment,
				assetCols.FileName:  in.GarmentImageName,
				assetCols.FileUrl:   in.GarmentImageUrl,
				assetCols.Sort:      2,
				assetCols.CreatedAt: now,
				assetCols.UpdatedAt: now,
			},
		}).Insert()
		return err
	})
	if err != nil {
		return nil, err
	}

	err = publishGenerateMessage(ctx, model.TryOnGenerateMessage{TaskId: taskId})
	if err != nil {
		_, _ = dao.AiTryOnTask.Ctx(ctx).Data(g.Map{
			cols.Status:     consts.TryOnTaskStatusFailed,
			cols.FailReason: fmt.Sprintf("任务已创建，但投递RabbitMQ失败：%v", err),
			cols.FinishedAt: gtime.Now(),
			cols.UpdatedAt:  gtime.Now(),
		}).Where(cols.Id, taskId).Update()
		return nil, gerror.Wrap(err, "试衣任务投递失败")
	}

	return &model.TryOnTaskCreateOutput{
		TaskId: taskId,
		TaskNo: taskNo,
		Status: consts.TryOnTaskStatusPending,
	}, nil
}

func (s *sTryOn) GetTaskDetail(ctx context.Context, in model.TryOnTaskDetailInput) (out *model.TryOnTaskDetailOutput, err error) {
	if in.TaskId <= 0 {
		return nil, gerror.New("任务ID不能为空")
	}

	var task entity.AiTryOnTask
	err = dao.AiTryOnTask.Ctx(ctx).
		Where(dao.AiTryOnTask.Columns().Id, in.TaskId).
		Limit(1).
		Scan(&task)
	if err != nil {
		return nil, err
	}
	if task.Id == 0 {
		return nil, gerror.New("试衣任务不存在")
	}

	var assets []*entity.AiTryOnAsset
	err = dao.AiTryOnAsset.Ctx(ctx).
		Where(dao.AiTryOnAsset.Columns().TaskId, in.TaskId).
		OrderAsc(dao.AiTryOnAsset.Columns().Sort).
		OrderAsc(dao.AiTryOnAsset.Columns().Id).
		Scan(&assets)
	if err != nil {
		return nil, err
	}

	return buildTaskDetailOutput(&task, assets), nil
}

func (s *sTryOn) GetTaskList(ctx context.Context, in model.TryOnTaskListInput) (out *model.TryOnTaskListOutput, err error) {
	page := in.Page
	if page <= 0 {
		page = 1
	}
	pageSize := in.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 50 {
		pageSize = 50
	}

	if in.Status != "" && !isValidTaskStatus(in.Status) {
		return nil, gerror.New("非法任务状态")
	}

	countModel := buildTaskListModel(ctx, in)
	total, err := countModel.Count()
	if err != nil {
		return nil, err
	}

	var tasks []*entity.AiTryOnTask
	err = buildTaskListModel(ctx, in).
		OrderDesc(dao.AiTryOnTask.Columns().Id).
		Page(page, pageSize).
		Scan(&tasks)
	if err != nil {
		return nil, err
	}

	list := make([]*model.TryOnTaskListItemOutput, 0, len(tasks))
	for _, item := range tasks {
		list = append(list, buildTaskListItemOutput(item))
	}

	return &model.TryOnTaskListOutput{
		List:     list,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (s *sTryOn) CallbackTask(ctx context.Context, in model.TryOnTaskCallbackInput) (out *model.TryOnTaskCallbackOutput, err error) {
	in.Status = strings.TrimSpace(in.Status)
	in.ResultImageName = strings.TrimSpace(in.ResultImageName)
	in.ResultImageUrl = strings.TrimSpace(in.ResultImageUrl)
	in.ResultSummary = strings.TrimSpace(in.ResultSummary)
	in.FailReason = strings.TrimSpace(in.FailReason)

	if in.TaskId <= 0 {
		return nil, gerror.New("任务ID不能为空")
	}
	if !isValidCallbackStatus(in.Status) {
		return nil, gerror.New("回写状态仅支持 processing、succeeded、failed")
	}

	cols := dao.AiTryOnTask.Columns()
	assetCols := dao.AiTryOnAsset.Columns()
	now := gtime.Now()

	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		count, err := tx.Model(dao.AiTryOnTask.Table()).Where(cols.Id, in.TaskId).Count()
		if err != nil {
			return err
		}
		if count == 0 {
			return gerror.New("试衣任务不存在")
		}

		updateData := g.Map{
			cols.Status:          in.Status,
			cols.ResultImageName: in.ResultImageName,
			cols.ResultImageUrl:  in.ResultImageUrl,
			cols.ResultSummary:   in.ResultSummary,
			cols.FailReason:      in.FailReason,
			cols.UpdatedAt:       now,
		}
		if in.Status == consts.TryOnTaskStatusSucceeded || in.Status == consts.TryOnTaskStatusFailed {
			updateData[cols.FinishedAt] = now
		}

		_, err = tx.Model(dao.AiTryOnTask.Table()).Data(updateData).Where(cols.Id, in.TaskId).Update()
		if err != nil {
			return err
		}

		if in.ResultImageUrl == "" {
			return nil
		}

		resultAssetCount, err := tx.Model(dao.AiTryOnAsset.Table()).
			Where(assetCols.TaskId, in.TaskId).
			Where(assetCols.AssetType, consts.TryOnAssetTypeResult).
			Count()
		if err != nil {
			return err
		}

		if resultAssetCount > 0 {
			_, err = tx.Model(dao.AiTryOnAsset.Table()).Data(g.Map{
				assetCols.FileName:  in.ResultImageName,
				assetCols.FileUrl:   in.ResultImageUrl,
				assetCols.UpdatedAt: now,
			}).
				Where(assetCols.TaskId, in.TaskId).
				Where(assetCols.AssetType, consts.TryOnAssetTypeResult).
				Update()
			return err
		}

		_, err = tx.Model(dao.AiTryOnAsset.Table()).Data(g.Map{
			assetCols.TaskId:    in.TaskId,
			assetCols.AssetType: consts.TryOnAssetTypeResult,
			assetCols.FileName:  in.ResultImageName,
			assetCols.FileUrl:   in.ResultImageUrl,
			assetCols.Sort:      3,
			assetCols.CreatedAt: now,
			assetCols.UpdatedAt: now,
		}).Insert()
		return err
	})
	if err != nil {
		return nil, err
	}

	return &model.TryOnTaskCallbackOutput{TaskId: in.TaskId, Status: in.Status}, nil
}

func buildTaskListModel(ctx context.Context, in model.TryOnTaskListInput) *gdb.Model {
	m := dao.AiTryOnTask.Ctx(ctx)
	cols := dao.AiTryOnTask.Columns()
	if in.UserId > 0 {
		m = m.Where(cols.UserId, in.UserId)
	}
	if in.Status != "" {
		m = m.Where(cols.Status, in.Status)
	}
	return m
}

func buildTaskListItemOutput(task *entity.AiTryOnTask) *model.TryOnTaskListItemOutput {
	providerKey, modelKey := normalizeStoredProviderSelection(task.ProviderKey, task.ModelKey)

	return &model.TryOnTaskListItemOutput{
		TaskId:           int64(task.Id),
		TaskNo:           task.TaskNo,
		UserId:           int64(task.UserId),
		Status:           task.Status,
		Prompt:           task.Prompt,
		ProviderKey:      providerKey,
		ModelKey:         modelKey,
		GarmentType:      task.GarmentType,
		FitPriority:      task.FitPriority,
		Strength:         int(task.Strength),
		ModelImageName:   task.ModelImageName,
		ModelImageUrl:    task.ModelImageUrl,
		GarmentImageName: task.GarmentImageName,
		GarmentImageUrl:  task.GarmentImageUrl,
		ResultImageName:  task.ResultImageName,
		ResultImageUrl:   task.ResultImageUrl,
		ResultSummary:    task.ResultSummary,
		FailReason:       task.FailReason,
		FinishedAt:       formatTime(task.FinishedAt),
		CreatedAt:        formatTime(task.CreatedAt),
		UpdatedAt:        formatTime(task.UpdatedAt),
	}
}

func buildTaskDetailOutput(task *entity.AiTryOnTask, assets []*entity.AiTryOnAsset) *model.TryOnTaskDetailOutput {
	assetOutputs := make([]*model.TryOnTaskAssetOutput, 0, len(assets))
	for _, item := range assets {
		assetOutputs = append(assetOutputs, &model.TryOnTaskAssetOutput{
			AssetType: item.AssetType,
			FileName:  item.FileName,
			FileUrl:   item.FileUrl,
		})
	}

	providerKey, modelKey := normalizeStoredProviderSelection(task.ProviderKey, task.ModelKey)

	return &model.TryOnTaskDetailOutput{
		TaskId:           int64(task.Id),
		TaskNo:           task.TaskNo,
		UserId:           int64(task.UserId),
		Status:           task.Status,
		Prompt:           task.Prompt,
		ProviderKey:      providerKey,
		ModelKey:         modelKey,
		GarmentType:      task.GarmentType,
		FitPriority:      task.FitPriority,
		Strength:         int(task.Strength),
		ModelImageName:   task.ModelImageName,
		ModelImageUrl:    task.ModelImageUrl,
		GarmentImageName: task.GarmentImageName,
		GarmentImageUrl:  task.GarmentImageUrl,
		ResultImageName:  task.ResultImageName,
		ResultImageUrl:   task.ResultImageUrl,
		ResultSummary:    task.ResultSummary,
		FailReason:       task.FailReason,
		FinishedAt:       formatTime(task.FinishedAt),
		CreatedAt:        formatTime(task.CreatedAt),
		UpdatedAt:        formatTime(task.UpdatedAt),
		Assets:           assetOutputs,
	}
}

func validateCreateInput(ctx context.Context, in model.TryOnTaskCreateInput) error {
	if in.Prompt == "" {
		return gerror.New("提示词不能为空")
	}
	if in.ModelImageUrl == "" {
		return gerror.New("模特图地址不能为空")
	}
	if in.GarmentImageUrl == "" {
		return gerror.New("服装图地址不能为空")
	}
	if _, _, err := resolveProviderModel(ctx, in.ProviderKey, in.ModelKey); err != nil {
		return err
	}
	if !isValidGarmentType(in.GarmentType) {
		return gerror.New("非法服装类型")
	}
	if !isValidFitPriority(in.FitPriority) {
		return gerror.New("非法试衣策略")
	}
	if in.Strength < 0 || in.Strength > 100 {
		return gerror.New("服装保留强度必须在0到100之间")
	}
	return nil
}

func isValidGarmentType(value string) bool {
	switch value {
	case "tops", "outerwear", "dress", "bottoms":
		return true
	default:
		return false
	}
}

func isValidFitPriority(value string) bool {
	switch value {
	case "fidelity", "balanced", "stylized":
		return true
	default:
		return false
	}
}

func isValidTaskStatus(value string) bool {
	switch value {
	case consts.TryOnTaskStatusPending, consts.TryOnTaskStatusProcessing, consts.TryOnTaskStatusSucceeded, consts.TryOnTaskStatusFailed:
		return true
	default:
		return false
	}
}

func isValidCallbackStatus(value string) bool {
	switch value {
	case consts.TryOnTaskStatusProcessing, consts.TryOnTaskStatusSucceeded, consts.TryOnTaskStatusFailed:
		return true
	default:
		return false
	}
}

func isValidAssetType(value string) bool {
	switch value {
	case consts.TryOnAssetTypeModel, consts.TryOnAssetTypeGarment, consts.TryOnAssetTypeResult:
		return true
	default:
		return false
	}
}

func generateTaskNo() string {
	return fmt.Sprintf("TO%s%s", gtime.Now().Format("YmdHis"), strings.ToUpper(grand.S(6)))
}

func formatTime(value *gtime.Time) string {
	if value == nil {
		return ""
	}
	return value.Format("Y-m-d H:i:s")
}
