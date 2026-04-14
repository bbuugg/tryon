package tryon

import (
	"context"
	"fmt"
	"server/internal/dto"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/google/uuid"

	"server/internal/consts"
	"server/internal/dao"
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

func (s *sTryOn) GetProviderOptions(ctx context.Context) (out *dto.TryOnProviderCatalogOutput, err error) {
	catalog, err := loadProviderCatalog(ctx)
	if err != nil {
		return nil, err
	}
	return buildProviderCatalogOutput(catalog), nil
}

func (s *sTryOn) CreateTask(ctx context.Context, in dto.TryOnTaskCreateInput) (out *dto.TryOnTaskCreateOutput, err error) {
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

	in.UserUuid = strings.TrimSpace(in.UserUuid)

	// 1. Create generic task record first (no MQ publish yet)
	taskNo, err := service.AiTask().CreateTaskRecord(ctx, consts.AiTaskTypeImageTryOn, in.UserUuid, g.Map{
		"prompt":            in.Prompt,
		"provider_key":      in.ProviderKey,
		"model_key":         in.ModelKey,
		"garment_type":      in.GarmentType,
		"fit_priority":      in.FitPriority,
		"strength":          in.Strength,
		"model_image_url":   in.ModelImageUrl,
		"garment_image_url": in.GarmentImageUrl,
	})
	if err != nil {
		return nil, gerror.Wrap(err, "创建通用任务失败")
	}

	now := gtime.Now()
	var taskId int64
	cols := dao.AiTryOnTask.Columns()
	assetCols := dao.AiTryOnAsset.Columns()

	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// ── 积分扣减 ──────────────────────────────────────────────
		walletCols := dao.WalletAccounts.Columns()
		type walletRow struct {
			Balance int64 `json:"balance"`
		}
		var wallet *walletRow
		if err := dao.WalletAccounts.Ctx(ctx).TX(tx).
			Where("user_id = ?", in.UserUuid).
			Where(fmt.Sprintf("%s IS NULL", walletCols.DeletedAt)).
			LockUpdate().
			Fields("balance").
			Scan(&wallet); err != nil {
			return err
		}
		if wallet == nil {
			return gerror.New("用户钱包不存在，请重新登录")
		}
		if wallet.Balance < consts.WalletTaskCostAmount {
			return gerror.Newf("积分不足（当前 %d，需要 %d）", wallet.Balance, consts.WalletTaskCostAmount)
		}
		balanceBefore := wallet.Balance
		balanceAfter := balanceBefore - consts.WalletTaskCostAmount
		if _, err := dao.WalletAccounts.Ctx(ctx).TX(tx).
			Where("user_id = ?", in.UserUuid).
			Where(fmt.Sprintf("%s IS NULL", walletCols.DeletedAt)).
			Decrement("balance", consts.WalletTaskCostAmount); err != nil {
			return err
		}
		ledgerOrderNo := uuid.Must(uuid.NewV7()).String()
		if _, err := dao.WalletLedger.Ctx(ctx).TX(tx).Insert(g.Map{
			"order_no":       ledgerOrderNo,
			"user_id":        in.UserUuid,
			"change_type":    consts.WalletChangeTypeTaskDeduct,
			"direction":      consts.WalletDirectionDebit,
			"amount":         consts.WalletTaskCostAmount,
			"balance_before": balanceBefore,
			"balance_after":  balanceAfter,
			"biz_type":       consts.WalletBizTypeTryOnTask,
			"biz_id":         taskNo,
			"created_at":     now,
			"updated_at":     now,
		}); err != nil {
			return err
		}
		// ─────────────────────────────────────────────────────────

		insertId, err := dao.AiTryOnTask.Ctx(ctx).TX(tx).Data(g.Map{
			cols.TaskNo:           taskNo,
			cols.UserId:           in.UserUuid,
			cols.Prompt:           in.Prompt,
			cols.ProviderKey:      in.ProviderKey,
			cols.ModelKey:         in.ModelKey,
			cols.GarmentType:      in.GarmentType,
			cols.FitPriority:      in.FitPriority,
			cols.Strength:         in.Strength,
			cols.ModelImageName:   in.ModelImageName,
			cols.ModelImageUrl:    in.ModelImageUrl,
			cols.ModelImageNo:     in.ModelImageNo,
			cols.GarmentImageName: in.GarmentImageName,
			cols.GarmentImageUrl:  in.GarmentImageUrl,
			cols.IsPublic:         0,
			cols.CreatedAt:        now,
			cols.UpdatedAt:        now,
		}).InsertAndGetId()
		if err != nil {
			return err
		}
		taskId = insertId

		_, err = dao.AiTryOnAsset.Ctx(ctx).TX(tx).Data([]g.Map{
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

	// 2. Publish task to MQ only after transaction commit
	if err := service.AiTask().PublishTask(ctx, taskNo); err != nil {
		// Log error but keep task record; caller may retry publish
		g.Log().Errorf(ctx, "Failed to publish try-on task %s: %v", taskNo, err)
	}

	return &dto.TryOnTaskCreateOutput{
		TaskNo: taskNo,
		Status: consts.TryOnTaskStatusPending,
	}, nil
}

func (s *sTryOn) DeleteTask(ctx context.Context, in dto.TryOnTaskDeleteInput) (out *dto.TryOnTaskDeleteOutput, err error) {
	in.TaskNo = strings.TrimSpace(in.TaskNo)
	in.UserUuid = strings.TrimSpace(in.UserUuid)
	if in.UserUuid == "" {
		return nil, gerror.New("请先登录")
	}
	if in.TaskNo == "" {
		return nil, gerror.New("任务编号不能为空")
	}

	task, err := getTaskByTaskNo(ctx, in.TaskNo)
	if err != nil {
		return nil, err
	}
	if task == nil || task.UserId != in.UserUuid {
		return nil, gerror.New("试衣任务不存在")
	}

	taskCols := dao.AiTryOnTask.Columns()
	assetCols := dao.AiTryOnAsset.Columns()
	now := gtime.Now()

	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := dao.AiTryOnTask.Ctx(ctx).TX(tx).Data(g.Map{
			taskCols.DeletedAt: now,
			taskCols.UpdatedAt: now,
		}).
			Where(taskCols.Id, task.Id).
			Where(fmt.Sprintf("%s IS NULL", taskCols.DeletedAt)).
			Update(); err != nil {
			return err
		}

		_, err := dao.AiTryOnAsset.Ctx(ctx).TX(tx).Data(g.Map{
			assetCols.DeletedAt: now,
			assetCols.UpdatedAt: now,
		}).
			Where(assetCols.TaskId, task.Id).
			Where(fmt.Sprintf("%s IS NULL", assetCols.DeletedAt)).
			Update()
		return err
	})
	if err != nil {
		return nil, err
	}

	return &dto.TryOnTaskDeleteOutput{TaskNo: task.TaskNo}, nil
}

func (s *sTryOn) GetTaskDetail(ctx context.Context, in dto.TryOnTaskDetailInput) (out *dto.TryOnTaskDetailOutput, err error) {
	in.TaskNo = strings.TrimSpace(in.TaskNo)
	in.UserUuid = strings.TrimSpace(in.UserUuid)
	if in.UserUuid == "" {
		return nil, gerror.New("请先登录")
	}
	if in.TaskNo == "" {
		return nil, gerror.New("任务编号不能为空")
	}

	task, err := getTaskByTaskNo(ctx, in.TaskNo)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, gerror.New("试衣任务不存在")
	}
	if task.UserId != in.UserUuid {
		return nil, gerror.New("试衣任务不存在")
	}

	return loadTaskDetailOutput(ctx, task)
}

func (s *sTryOn) GetPublicTaskDetail(ctx context.Context, in dto.TryOnPublicTaskDetailInput) (out *dto.TryOnTaskDetailOutput, err error) {
	in.TaskNo = strings.TrimSpace(in.TaskNo)
	if in.TaskNo == "" {
		return nil, gerror.New("任务编号不能为空")
	}

	task, err := getTaskByTaskNo(ctx, in.TaskNo)
	if err != nil {
		return nil, err
	}
	if task == nil || task.IsPublic == 0 {
		return nil, gerror.New("分享内容不存在或未公开")
	}

	return loadTaskDetailOutput(ctx, task)

}

func (s *sTryOn) GetPublicTaskList(ctx context.Context, in dto.TryOnPublicTaskListInput) (out *dto.TryOnTaskListOutput, err error) {
	page := in.Page
	if page <= 0 {
		page = 1
	}
	pageSize := in.PageSize
	if pageSize <= 0 {
		pageSize = 6
	}
	if pageSize > 24 {
		pageSize = 24
	}

	countModel := buildPublicTaskListModel(ctx)
	total, err := countModel.Count()
	if err != nil {
		return nil, err
	}

	var tasks []*tryOnTaskWithAiStatus
	err = buildPublicTaskListModel(ctx).
		Fields(buildTryOnTaskWithAiFields()).
		OrderDesc(fmt.Sprintf("%s.%s", dao.AiTryOnTask.Table(), dao.AiTryOnTask.Columns().Id)).
		Page(page, pageSize).
		Scan(&tasks)
	if err != nil {
		return nil, err
	}

	list := make([]*dto.TryOnTaskListItemOutput, 0, len(tasks))
	for _, item := range tasks {
		list = append(list, buildTaskListItemOutput(item))
	}

	return &dto.TryOnTaskListOutput{
		List:     list,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (s *sTryOn) UpdateTaskPublic(ctx context.Context, in dto.TryOnUpdateTaskPublicInput) (out *dto.TryOnUpdateTaskPublicOutput, err error) {
	in.TaskNo = strings.TrimSpace(in.TaskNo)
	in.UserUuid = strings.TrimSpace(in.UserUuid)
	if in.UserUuid == "" {
		return nil, gerror.New("请先登录")
	}
	if in.TaskNo == "" {
		return nil, gerror.New("任务编号不能为空")
	}

	task, err := getTaskByTaskNo(ctx, in.TaskNo)
	if err != nil {
		return nil, err
	}
	if task == nil || task.UserId != in.UserUuid {
		return nil, gerror.New("试衣任务不存在")
	}

	cols := dao.AiTryOnTask.Columns()
	_, err = dao.AiTryOnTask.Ctx(ctx).
		Data(g.Map{
			cols.IsPublic:  boolToTinyInt(in.IsPublic),
			cols.UpdatedAt: gtime.Now(),
		}).
		Where(cols.Id, task.Id).
		Where(fmt.Sprintf("%s IS NULL", cols.DeletedAt)).
		Update()
	if err != nil {
		return nil, err
	}

	return &dto.TryOnUpdateTaskPublicOutput{TaskNo: task.TaskNo, IsPublic: in.IsPublic}, nil
}

func (s *sTryOn) GetTaskList(ctx context.Context, in dto.TryOnTaskListInput) (out *dto.TryOnTaskListOutput, err error) {
	in.UserUuid = strings.TrimSpace(in.UserUuid)
	if in.UserUuid == "" {
		return nil, gerror.New("请先登录")
	}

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

	var tasks []*tryOnTaskWithAiStatus
	err = buildTaskListModel(ctx, in).
		Fields(buildTryOnTaskWithAiFields()).
		OrderDesc(fmt.Sprintf("%s.%s", dao.AiTryOnTask.Table(), dao.AiTryOnTask.Columns().Id)).
		Page(page, pageSize).
		Scan(&tasks)
	if err != nil {
		return nil, err
	}

	list := make([]*dto.TryOnTaskListItemOutput, 0, len(tasks))
	for _, item := range tasks {
		list = append(list, buildTaskListItemOutput(item))
	}

	return &dto.TryOnTaskListOutput{
		List:     list,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (s *sTryOn) CallbackTask(ctx context.Context, in dto.TryOnTaskCallbackInput) (out *dto.TryOnTaskCallbackOutput, err error) {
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

	taskCols := dao.AiTryOnTask.Columns()
	aiCols := dao.AiTask.Columns()
	assetCols := dao.AiTryOnAsset.Columns()
	now := gtime.Now()

	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var task entity.AiTryOnTask
		if err := dao.AiTryOnTask.Ctx(ctx).TX(tx).
			Where(taskCols.Id, in.TaskId).
			Where(fmt.Sprintf("%s IS NULL", taskCols.DeletedAt)).
			LockUpdate().
			Limit(1).
			Scan(&task); err != nil {
			return err
		}
		if task.Id == 0 {
			return gerror.New("试衣任务不存在")
		}

		var aiTask entity.AiTask
		if err := dao.AiTask.Ctx(ctx).TX(tx).
			Where(aiCols.TaskNo, task.TaskNo).
			Where(fmt.Sprintf("%s IS NULL", aiCols.DeletedAt)).
			LockUpdate().
			Limit(1).
			Scan(&aiTask); err != nil {
			return err
		}
		if aiTask.Id == 0 {
			return gerror.New("任务不存在")
		}

		shouldRefund := shouldRefundTaskPoints(aiTask.Status, in.Status)

		aiUpdate := g.Map{
			aiCols.Status:     in.Status,
			aiCols.FailReason: in.FailReason,
			aiCols.UpdatedAt:  now,
		}
		if in.Status == consts.TryOnTaskStatusSucceeded || in.Status == consts.TryOnTaskStatusFailed {
			aiUpdate[aiCols.FinishedAt] = now
		}
		if _, err := dao.AiTask.Ctx(ctx).TX(tx).
			Data(aiUpdate).
			Where(aiCols.Id, aiTask.Id).
			Update(); err != nil {
			return err
		}

		updateData := g.Map{
			taskCols.ResultImageName: in.ResultImageName,
			taskCols.ResultImageUrl:  in.ResultImageUrl,
			taskCols.ResultSummary:   in.ResultSummary,
			taskCols.UpdatedAt:       now,
		}

		_, err = dao.AiTryOnTask.Ctx(ctx).TX(tx).Data(updateData).
			Where(taskCols.Id, in.TaskId).
			Where(fmt.Sprintf("%s IS NULL", taskCols.DeletedAt)).
			Update()
		if err != nil {
			return err
		}

		if shouldRefund {
			if err = refundTryOnTaskPoints(ctx, tx, task.TaskNo, now); err != nil {
				return err
			}
		}

		if in.Status == consts.TryOnTaskStatusSucceeded {
			if err = deductImagePoints(ctx, tx, task, now); err != nil {
				return err
			}
		}

		if in.ResultImageUrl == "" {
			return nil
		}

		resultAssetCount, err := dao.AiTryOnAsset.Ctx(ctx).TX(tx).
			Where(assetCols.TaskId, in.TaskId).
			Where(assetCols.AssetType, consts.TryOnAssetTypeResult).
			Where(fmt.Sprintf("%s IS NULL", assetCols.DeletedAt)).
			Count()
		if err != nil {
			return err
		}

		if resultAssetCount > 0 {
			_, err = dao.AiTryOnAsset.Ctx(ctx).TX(tx).Data(g.Map{
				assetCols.FileName:  in.ResultImageName,
				assetCols.FileUrl:   in.ResultImageUrl,
				assetCols.UpdatedAt: now,
			}).
				Where(assetCols.TaskId, in.TaskId).
				Where(assetCols.AssetType, consts.TryOnAssetTypeResult).
				Where(fmt.Sprintf("%s IS NULL", assetCols.DeletedAt)).
				Update()
			return err
		}

		_, err = dao.AiTryOnAsset.Ctx(ctx).TX(tx).Data(g.Map{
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

	return &dto.TryOnTaskCallbackOutput{TaskId: in.TaskId, Status: in.Status}, nil
}

func shouldRefundTaskPoints(currentStatus string, targetStatus string) bool {
	if targetStatus != consts.TryOnTaskStatusFailed {
		return false
	}

	switch currentStatus {
	case consts.TryOnTaskStatusPending, consts.TryOnTaskStatusProcessing:
		return true
	default:
		return false
	}
}

func refundTryOnTaskPoints(ctx context.Context, tx gdb.TX, taskNo string, now *gtime.Time) error {
	ledgerCols := dao.WalletLedger.Columns()
	walletCols := dao.WalletAccounts.Columns()

	type chargeLedgerRow struct {
		UserId string `json:"user_id"`
		Amount int64  `json:"amount"`
	}
	var chargeLedger *chargeLedgerRow
	if err := dao.WalletLedger.Ctx(ctx).TX(tx).
		Where(ledgerCols.BizType, consts.WalletBizTypeTryOnTask).
		Where(ledgerCols.BizId, taskNo).
		Where(ledgerCols.ChangeType, consts.WalletChangeTypeTaskDeduct).
		Where(fmt.Sprintf("%s IS NULL", ledgerCols.DeletedAt)).
		Limit(1).
		Scan(&chargeLedger); err != nil {
		return err
	}
	if chargeLedger == nil || strings.TrimSpace(chargeLedger.UserId) == "" {
		return gerror.New("未找到试穿任务扣费记录")
	}

	refundCount, err := dao.WalletLedger.Ctx(ctx).TX(tx).
		Where(ledgerCols.BizType, consts.WalletBizTypeTryOnTask).
		Where(ledgerCols.BizId, taskNo).
		Where(ledgerCols.ChangeType, consts.WalletChangeTypeTaskRefund).
		Where(fmt.Sprintf("%s IS NULL", ledgerCols.DeletedAt)).
		Count()
	if err != nil {
		return err
	}
	if refundCount > 0 {
		return nil
	}

	type walletRow struct {
		Balance int64 `json:"balance"`
	}
	var wallet *walletRow
	if err = dao.WalletAccounts.Ctx(ctx).TX(tx).
		Where(walletCols.UserId, chargeLedger.UserId).
		Where(fmt.Sprintf("%s IS NULL", walletCols.DeletedAt)).
		LockUpdate().
		Fields(walletCols.Balance).
		Limit(1).
		Scan(&wallet); err != nil {
		return err
	}
	if wallet == nil {
		return gerror.New("用户钱包不存在，无法返还积分")
	}

	refundAmount := chargeLedger.Amount
	if refundAmount <= 0 {
		refundAmount = consts.WalletTaskCostAmount
	}
	balanceBefore := wallet.Balance
	balanceAfter := balanceBefore + refundAmount

	if _, err = dao.WalletAccounts.Ctx(ctx).TX(tx).
		Where(walletCols.UserId, chargeLedger.UserId).
		Where(fmt.Sprintf("%s IS NULL", walletCols.DeletedAt)).
		Increment(walletCols.Balance, refundAmount); err != nil {
		return err
	}

	ledgerOrderNo := uuid.Must(uuid.NewV7()).String()
	_, err = dao.WalletLedger.Ctx(ctx).TX(tx).Insert(g.Map{
		ledgerCols.OrderNo:       ledgerOrderNo,
		ledgerCols.UserId:        chargeLedger.UserId,
		ledgerCols.ChangeType:    consts.WalletChangeTypeTaskRefund,
		ledgerCols.Direction:     consts.WalletDirectionCredit,
		ledgerCols.Amount:        refundAmount,
		ledgerCols.BalanceBefore: balanceBefore,
		ledgerCols.BalanceAfter:  balanceAfter,
		ledgerCols.BizType:       consts.WalletBizTypeTryOnTask,
		ledgerCols.BizId:         taskNo,
		ledgerCols.CreatedAt:     now,
		ledgerCols.UpdatedAt:     now,
	})
	return err
}

// deductImagePoints 任务成功后扣除使用他人图片的积分，并给图片 owner 结算收益
func deductImagePoints(ctx context.Context, tx gdb.TX, task entity.AiTryOnTask, now *gtime.Time) error {
	if task.ModelImageNo == "" {
		return nil
	}

	// 查图片价格和 owner
	userImageCols := dao.UserImage.Columns()
	type imageRow struct {
		UserId     string `json:"user_id"`
		PointsCost int64  `json:"points_cost"`
	}
	var img *imageRow
	if err := dao.UserImage.Ctx(ctx).TX(tx).
		Fields(userImageCols.UserId, userImageCols.PointsCost).
		Where(userImageCols.ImageNo, task.ModelImageNo).
		WhereNull(userImageCols.DeletedAt).
		Limit(1).
		Scan(&img); err != nil {
		return err
	}
	if img == nil || img.PointsCost <= 0 {
		// 免费图片，只增加使用次数
		_, err := dao.UserImage.Ctx(ctx).TX(tx).
			Where(userImageCols.ImageNo, task.ModelImageNo).
			Increment(userImageCols.UseCount, 1)
		return err
	}

	ledgerCols := dao.WalletLedger.Columns()
	walletCols := dao.WalletAccounts.Columns()

	// 检查是否已扣过（幂等）
	deductCount, err := dao.WalletLedger.Ctx(ctx).TX(tx).
		Where(ledgerCols.BizType, consts.WalletBizTypeUserImage).
		Where(ledgerCols.BizId, task.TaskNo).
		Where(ledgerCols.ChangeType, consts.WalletChangeTypeImageDeduct).
		WhereNull(ledgerCols.DeletedAt).
		Count()
	if err != nil {
		return err
	}
	if deductCount > 0 {
		return nil
	}

	// 扣使用者积分
	var userWallet *struct{ Balance int64 }
	if err = dao.WalletAccounts.Ctx(ctx).TX(tx).
		Where(walletCols.UserId, task.UserId).
		WhereNull(walletCols.DeletedAt).
		LockUpdate().
		Fields(walletCols.Balance).
		Limit(1).
		Scan(&userWallet); err != nil {
		return err
	}
	if userWallet == nil {
		return gerror.New("使用者钱包不存在")
	}
	if userWallet.Balance < img.PointsCost {
		return gerror.New("积分不足，无法使用该图片")
	}
	newUserBalance := userWallet.Balance - img.PointsCost
	if _, err = dao.WalletAccounts.Ctx(ctx).TX(tx).
		Data(g.Map{walletCols.Balance: newUserBalance, walletCols.UpdatedAt: now}).
		Where(walletCols.UserId, task.UserId).
		WhereNull(walletCols.DeletedAt).
		Update(); err != nil {
		return err
	}
	if _, err = dao.WalletLedger.Ctx(ctx).TX(tx).Data(g.Map{
		ledgerCols.UserId:      task.UserId,
		ledgerCols.ChangeType:  consts.WalletChangeTypeImageDeduct,
		ledgerCols.Direction:   consts.WalletDirectionDebit,
		ledgerCols.Amount:      img.PointsCost,
		ledgerCols.BalanceAfter:     newUserBalance,
		ledgerCols.BizType:     consts.WalletBizTypeUserImage,
		ledgerCols.BizId:       task.TaskNo,
		ledgerCols.CreatedAt:   now,
		ledgerCols.UpdatedAt:   now,
	}).Insert(); err != nil {
		return err
	}

	// 给图片 owner 结算收益
	var ownerWallet *struct{ Balance int64 }
	if err = dao.WalletAccounts.Ctx(ctx).TX(tx).
		Where(walletCols.UserId, img.UserId).
		WhereNull(walletCols.DeletedAt).
		LockUpdate().
		Fields(walletCols.Balance).
		Limit(1).
		Scan(&ownerWallet); err != nil {
		return err
	}
	if ownerWallet == nil {
		return gerror.New("图片上传者钱包不存在")
	}
	newOwnerBalance := ownerWallet.Balance + img.PointsCost
	if _, err = dao.WalletAccounts.Ctx(ctx).TX(tx).
		Data(g.Map{walletCols.Balance: newOwnerBalance, walletCols.UpdatedAt: now}).
		Where(walletCols.UserId, img.UserId).
		WhereNull(walletCols.DeletedAt).
		Update(); err != nil {
		return err
	}
	if _, err = dao.WalletLedger.Ctx(ctx).TX(tx).Data(g.Map{
		ledgerCols.UserId:      img.UserId,
		ledgerCols.ChangeType:  consts.WalletChangeTypeImageEarning,
		ledgerCols.Direction:   consts.WalletDirectionCredit,
		ledgerCols.Amount:      img.PointsCost,
		ledgerCols.BalanceAfter:     newOwnerBalance,
		ledgerCols.BizType:     consts.WalletBizTypeUserImage,
		ledgerCols.BizId:       task.TaskNo,
		ledgerCols.CreatedAt:   now,
		ledgerCols.UpdatedAt:   now,
	}).Insert(); err != nil {
		return err
	}

	// 增加图片使用次数
	_, err = dao.UserImage.Ctx(ctx).TX(tx).
		Where(userImageCols.ImageNo, task.ModelImageNo).
		Increment(userImageCols.UseCount, 1)
	return err
}

type tryOnTaskColumns struct {
	Id             string
	TaskNo         string
	UserId         string
	DeletedAt      string
	ResultImageUrl string
	IsPublic       string
}

type aiTaskColumns struct {
	TaskNo     string
	Status     string
	FinishedAt string
	FailReason string
}

func buildTryOnTaskWithAiModel(ctx context.Context) (*gdb.Model, string, tryOnTaskColumns, string, aiTaskColumns) {
	tryOnTable := dao.AiTryOnTask.Table()
	aiTable := dao.AiTask.Table()
	rawTryCols := dao.AiTryOnTask.Columns()
	rawAiCols := dao.AiTask.Columns()
	tryCols := tryOnTaskColumns{
		Id:             rawTryCols.Id,
		TaskNo:         rawTryCols.TaskNo,
		UserId:         rawTryCols.UserId,
		DeletedAt:      rawTryCols.DeletedAt,
		ResultImageUrl: rawTryCols.ResultImageUrl,
		IsPublic:       rawTryCols.IsPublic,
	}
	aiCols := aiTaskColumns{
		TaskNo:     rawAiCols.TaskNo,
		Status:     rawAiCols.Status,
		FinishedAt: rawAiCols.FinishedAt,
		FailReason: rawAiCols.FailReason,
	}
	model := dao.AiTryOnTask.Ctx(ctx).
		LeftJoin(aiTable, fmt.Sprintf("%s.%s=%s.%s", tryOnTable, tryCols.TaskNo, aiTable, aiCols.TaskNo))
	return model, tryOnTable, tryCols, aiTable, aiCols
}

func buildTryOnTaskWithAiFields() string {
	tryOnTable := dao.AiTryOnTask.Table()
	aiTable := dao.AiTask.Table()
	aiCols := dao.AiTask.Columns()
	return strings.Join([]string{
		fmt.Sprintf("%s.*", tryOnTable),
		fmt.Sprintf("%s.%s AS status", aiTable, aiCols.Status),
		fmt.Sprintf("%s.%s AS finished_at", aiTable, aiCols.FinishedAt),
		fmt.Sprintf("%s.%s AS fail_reason", aiTable, aiCols.FailReason),
	}, ",")
}

func buildTaskListModel(ctx context.Context, in dto.TryOnTaskListInput) *gdb.Model {
	m, tryOnTable, tryCols, aiTable, aiCols := buildTryOnTaskWithAiModel(ctx)
	m = m.Where(fmt.Sprintf("%s.%s", tryOnTable, tryCols.UserId), in.UserUuid)
	m = m.Where(fmt.Sprintf("%s.%s IS NULL", tryOnTable, tryCols.DeletedAt))
	if in.Status != "" {
		m = m.Where(fmt.Sprintf("%s.%s", aiTable, aiCols.Status), in.Status)
	}
	return m
}

func buildPublicTaskListModel(ctx context.Context) *gdb.Model {
	m, tryOnTable, tryCols, aiTable, aiCols := buildTryOnTaskWithAiModel(ctx)
	m = m.Where(fmt.Sprintf("%s.%s", tryOnTable, tryCols.IsPublic), 1)
	m = m.Where(fmt.Sprintf("%s.%s", aiTable, aiCols.Status), consts.TryOnTaskStatusSucceeded)
	m = m.Where(fmt.Sprintf("%s.%s <> ?", tryOnTable, tryCols.ResultImageUrl), "")
	m = m.Where(fmt.Sprintf("%s.%s IS NULL", tryOnTable, tryCols.DeletedAt))
	return m
}

type tryOnTaskWithAiStatus struct {
	entity.AiTryOnTask
	Status     string      `json:"status" orm:"status"`
	FinishedAt *gtime.Time `json:"finishedAt" orm:"finished_at"`
	FailReason string      `json:"failReason" orm:"fail_reason"`
}

func buildTaskListItemOutput(task *tryOnTaskWithAiStatus) *dto.TryOnTaskListItemOutput {
	return &dto.TryOnTaskListItemOutput{
		TaskNo:           task.TaskNo,
		Status:           task.Status,
		Prompt:           task.Prompt,
		ProviderKey:      task.ProviderKey,
		ModelKey:         task.ModelKey,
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
		IsPublic:         task.IsPublic > 0,
		FinishedAt:       formatTime(task.FinishedAt),
		CreatedAt:        formatTime(task.CreatedAt),
		UpdatedAt:        formatTime(task.UpdatedAt),
	}
}

func buildTaskDetailOutput(task *tryOnTaskWithAiStatus, assets []*entity.AiTryOnAsset, queuePosition, aheadCount int) *dto.TryOnTaskDetailOutput {
	assetOutputs := make([]*dto.TryOnTaskAssetOutput, 0, len(assets))
	for _, item := range assets {
		assetOutputs = append(assetOutputs, &dto.TryOnTaskAssetOutput{
			AssetType: item.AssetType,
			FileName:  item.FileName,
			FileUrl:   item.FileUrl,
		})
	}

	return &dto.TryOnTaskDetailOutput{
		TaskNo:           task.TaskNo,
		Status:           task.Status,
		Prompt:           task.Prompt,
		ProviderKey:      task.ProviderKey,
		ModelKey:         task.ModelKey,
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
		IsPublic:         task.IsPublic > 0,
		FinishedAt:       formatTime(task.FinishedAt),
		CreatedAt:        formatTime(task.CreatedAt),
		UpdatedAt:        formatTime(task.UpdatedAt),
		QueuePosition:    queuePosition,
		AheadCount:       aheadCount,
		Assets:           assetOutputs,
	}
}

func getTaskQueueInfo(ctx context.Context, task *tryOnTaskWithAiStatus) (queuePosition, aheadCount int, err error) {
	if task == nil || task.Status != consts.TryOnTaskStatusPending {
		return 0, 0, nil
	}

	m, tryOnTable, tryCols, aiTable, aiCols := buildTryOnTaskWithAiModel(ctx)
	aheadCount, err = m.
		WhereIn(fmt.Sprintf("%s.%s", aiTable, aiCols.Status), g.Slice{consts.TryOnTaskStatusPending, consts.TryOnTaskStatusProcessing}).
		Where(fmt.Sprintf("%s.%s IS NULL", tryOnTable, tryCols.DeletedAt)).
		Where(fmt.Sprintf("%s.%s < ?", tryOnTable, tryCols.Id), task.Id).
		Count()
	if err != nil {
		return 0, 0, err
	}

	return aheadCount + 1, aheadCount, nil
}

func getTaskByTaskNo(ctx context.Context, taskNo string) (*tryOnTaskWithAiStatus, error) {
	m, tryOnTable, tryCols, aiTable, aiCols := buildTryOnTaskWithAiModel(ctx)
	var task tryOnTaskWithAiStatus
	err := m.Fields(
		fmt.Sprintf("%s.*", tryOnTable),
		fmt.Sprintf("%s.%s AS status", aiTable, aiCols.Status),
		fmt.Sprintf("%s.%s AS finished_at", aiTable, aiCols.FinishedAt),
		fmt.Sprintf("%s.%s AS fail_reason", aiTable, aiCols.FailReason),
	).
		Where(fmt.Sprintf("%s.%s", tryOnTable, tryCols.TaskNo), taskNo).
		Where(fmt.Sprintf("%s.%s IS NULL", tryOnTable, tryCols.DeletedAt)).
		Limit(1).
		Scan(&task)
	if err != nil {
		return nil, err
	}
	if task.Id == 0 {
		return nil, nil
	}
	return &task, nil
}

func loadTaskAssets(ctx context.Context, taskId uint64) ([]*entity.AiTryOnAsset, error) {
	assetCols := dao.AiTryOnAsset.Columns()
	var assets []*entity.AiTryOnAsset
	err := dao.AiTryOnAsset.Ctx(ctx).
		Where(assetCols.TaskId, taskId).
		Where(fmt.Sprintf("%s IS NULL", assetCols.DeletedAt)).
		OrderAsc(assetCols.Sort).
		OrderAsc(assetCols.Id).
		Scan(&assets)
	if err != nil {
		return nil, err
	}
	return assets, nil
}

func loadTaskDetailOutput(ctx context.Context, task *tryOnTaskWithAiStatus) (*dto.TryOnTaskDetailOutput, error) {
	if task == nil || task.Id == 0 {
		return nil, gerror.New("试衣任务不存在")
	}

	assets, err := loadTaskAssets(ctx, task.Id)
	if err != nil {
		return nil, err
	}

	queuePosition, aheadCount, err := getTaskQueueInfo(ctx, task)
	if err != nil {
		return nil, err
	}

	return buildTaskDetailOutput(task, assets, queuePosition, aheadCount), nil
}

func boolToTinyInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func validateCreateInput(ctx context.Context, in dto.TryOnTaskCreateInput) error {
	if in.UserUuid == "" {
		return gerror.New("请先登录")
	}
	if in.Prompt == "" {
		return gerror.New("提示词不能为空")
	}
	if in.ModelImageUrl == "" {
		return gerror.New("模特图地址不能为空")
	}
	if in.GarmentImageUrl == "" {
		return gerror.New("服饰图地址不能为空")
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
	case "tops", "outerwear", "dress", "bottoms", "accessories", "full_body":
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

func formatTime(value *gtime.Time) string {
	if value == nil {
		return ""
	}
	return value.Format("Y-m-d H:i:s")
}
