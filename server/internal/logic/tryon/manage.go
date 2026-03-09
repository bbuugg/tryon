package tryon

import (
	"context"
	"encoding/json"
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
	"server/utility/authctx"
)

func (s *sTryOn) GetProviderManageList(ctx context.Context, in dto.TryOnProviderManageListInput) (out *dto.TryOnProviderManageListOutput, err error) {
	providerCols := dao.AiProvider.Columns()
	var providers []*entity.AiProvider
	err = dao.AiProvider.Ctx(ctx).
		Where(fmt.Sprintf("%s IS NULL", providerCols.DeletedAt)).
		OrderAsc(providerCols.Sort).
		OrderAsc(providerCols.Id).
		Scan(&providers)
	if err != nil {
		return nil, err
	}

	list := make([]*dto.TryOnProviderManageItemOutput, 0, len(providers))
	for _, item := range providers {
		list = append(list, &dto.TryOnProviderManageItemOutput{
			Id:           int64(item.Id),
			ProviderKey:  item.ProviderKey,
			AdapterKey:   item.AdapterKey,
			ProviderName: item.ProviderName,
			Description:  item.Description,
			Status:       item.Status,
			Sort:         item.Sort,
			ConfigJson:   item.ConfigJson,
			HasAdapter:   getTryOnProviderAdapter(item.AdapterKey) != nil,
		})
	}

	return &dto.TryOnProviderManageListOutput{List: list}, nil
}

func (s *sTryOn) SaveProvider(ctx context.Context, in dto.TryOnProviderSaveInput) (out *dto.TryOnProviderSaveOutput, err error) {
	in.ProviderKey = strings.TrimSpace(in.ProviderKey)
	in.AdapterKey = strings.TrimSpace(in.AdapterKey)
	in.ProviderName = strings.TrimSpace(in.ProviderName)
	in.Description = strings.TrimSpace(in.Description)
	in.ConfigJson, err = normalizeConfigJSON(in.ConfigJson)
	if err != nil {
		return nil, err
	}
	if in.ProviderKey == "" {
		return nil, gerror.New("服务商标识不能为空")
	}
	if in.ProviderName == "" {
		return nil, gerror.New("服务商名称不能为空")
	}
	if in.AdapterKey == "" {
		return nil, gerror.New("适配器标识不能为空")
	}
	if !isValidEnableStatus(in.Status) {
		return nil, gerror.New("服务商状态仅支持 0 或 1")
	}
	if getTryOnProviderAdapter(in.AdapterKey) == nil {
		return nil, gerror.Newf("不支持的试衣适配器: %s", in.AdapterKey)
	}

	providerCols := dao.AiProvider.Columns()
	exists, err := dao.AiProvider.Ctx(ctx).
		Where(providerCols.ProviderKey, in.ProviderKey).
		Where(fmt.Sprintf("%s IS NULL", providerCols.DeletedAt)).
		WhereNot(providerCols.Id, in.Id).
		Count()
	if err != nil {
		return nil, err
	}
	if exists > 0 {
		return nil, gerror.Newf("服务商标识已存在: %s", in.ProviderKey)
	}

	now := gtime.Now()
	data := g.Map{
		providerCols.ProviderKey:  in.ProviderKey,
		providerCols.AdapterKey:   in.AdapterKey,
		providerCols.ProviderName: in.ProviderName,
		providerCols.Description:  in.Description,
		providerCols.Status:       in.Status,
		providerCols.Sort:         in.Sort,
		providerCols.ConfigJson:   nullableJSONString(in.ConfigJson),
		providerCols.UpdatedAt:    now,
	}

	if in.Id > 0 {
		count, err := dao.AiProvider.Ctx(ctx).
			Where(providerCols.Id, in.Id).
			Where(fmt.Sprintf("%s IS NULL", providerCols.DeletedAt)).
			Count()
		if err != nil {
			return nil, err
		}
		if count == 0 {
			return nil, gerror.New("AI 服务商不存在")
		}

		_, err = dao.AiProvider.Ctx(ctx).Data(data).Where(providerCols.Id, in.Id).Update()
		if err != nil {
			return nil, err
		}
		return &dto.TryOnProviderSaveOutput{Id: in.Id}, nil
	}

	data[providerCols.CreatedAt] = now
	id, err := dao.AiProvider.Ctx(ctx).Data(data).InsertAndGetId()
	if err != nil {
		return nil, err
	}
	return &dto.TryOnProviderSaveOutput{Id: id}, nil
}

func (s *sTryOn) DeleteProvider(ctx context.Context, in dto.TryOnProviderDeleteInput) (out *dto.TryOnProviderDeleteOutput, err error) {
	if in.Id <= 0 {
		return nil, gerror.New("服务商ID不能为空")
	}

	providerCols := dao.AiProvider.Columns()
	modelCols := dao.AiModel.Columns()
	now := gtime.Now()

	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		count, err := tx.Model(dao.AiProvider.Table()).
			Where(providerCols.Id, in.Id).
			Where(fmt.Sprintf("%s IS NULL", providerCols.DeletedAt)).
			Count()
		if err != nil {
			return err
		}
		if count == 0 {
			return gerror.New("AI 服务商不存在")
		}

		modelCount, err := tx.Model(dao.AiModel.Table()).
			Where(modelCols.ProviderId, in.Id).
			Where(fmt.Sprintf("%s IS NULL", modelCols.DeletedAt)).
			Count()
		if err != nil {
			return err
		}
		if modelCount > 0 {
			return gerror.New("请先删除该服务商下的模型")
		}

		_, err = tx.Model(dao.AiProvider.Table()).Data(g.Map{
			providerCols.DeletedAt: now,
			providerCols.UpdatedAt: now,
		}).
			Where(providerCols.Id, in.Id).
			Where(fmt.Sprintf("%s IS NULL", providerCols.DeletedAt)).
			Update()
		return err
	})
	if err != nil {
		return nil, err
	}

	return &dto.TryOnProviderDeleteOutput{Id: in.Id}, nil
}

func (s *sTryOn) GetModelManageList(ctx context.Context, in dto.TryOnModelManageListInput) (out *dto.TryOnModelManageListOutput, err error) {
	modelCols := dao.AiModel.Columns()
	providerCols := dao.AiProvider.Columns()
	query := dao.AiModel.Ctx(ctx).
		LeftJoin(fmt.Sprintf("%s p", dao.AiProvider.Table()), fmt.Sprintf("p.%s=%s.%s", providerCols.Id, dao.AiModel.Table(), modelCols.ProviderId)).
		Where(fmt.Sprintf("%s.%s IS NULL", dao.AiModel.Table(), modelCols.DeletedAt)).
		Where(fmt.Sprintf("p.%s IS NULL", providerCols.DeletedAt))
	if in.ProviderId > 0 {
		query = query.Where(fmt.Sprintf("%s.%s", dao.AiModel.Table(), modelCols.ProviderId), in.ProviderId)
	}

	var rows []struct {
		entity.AiModel
		ProviderKey  string `json:"providerKey"`
		ProviderName string `json:"providerName"`
	}
	err = query.Fields(
		fmt.Sprintf("%s.*", dao.AiModel.Table()),
		fmt.Sprintf("p.%s AS provider_key", providerCols.ProviderKey),
		fmt.Sprintf("p.%s AS provider_name", providerCols.ProviderName),
	).
		OrderAsc(fmt.Sprintf("%s.%s", dao.AiModel.Table(), modelCols.ProviderId)).
		OrderAsc(fmt.Sprintf("%s.%s", dao.AiModel.Table(), modelCols.Sort)).
		OrderAsc(fmt.Sprintf("%s.%s", dao.AiModel.Table(), modelCols.Id)).
		Scan(&rows)
	if err != nil {
		return nil, err
	}

	list := make([]*dto.TryOnModelManageItemOutput, 0, len(rows))
	for _, item := range rows {
		list = append(list, &dto.TryOnModelManageItemOutput{
			Id:           int64(item.Id),
			ProviderId:   int64(item.ProviderId),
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

	return &dto.TryOnModelManageListOutput{List: list}, nil
}

func (s *sTryOn) SaveModel(ctx context.Context, in dto.TryOnModelSaveInput) (out *dto.TryOnModelSaveOutput, err error) {
	in.ModelKey = strings.TrimSpace(in.ModelKey)
	in.ModelName = strings.TrimSpace(in.ModelName)
	in.Description = strings.TrimSpace(in.Description)
	in.Capability = strings.TrimSpace(in.Capability)
	in.ConfigJson, err = normalizeConfigJSON(in.ConfigJson)
	if err != nil {
		return nil, err
	}
	if in.ProviderId <= 0 {
		return nil, gerror.New("服务商ID不能为空")
	}
	if in.ModelKey == "" {
		return nil, gerror.New("模型标识不能为空")
	}
	if in.ModelName == "" {
		return nil, gerror.New("模型名称不能为空")
	}
	if !isValidEnableStatus(in.Status) {
		return nil, gerror.New("模型状态仅支持 0 或 1")
	}
	if !isValidBinaryFlag(in.IsDefault) {
		return nil, gerror.New("默认模型标记仅支持 0 或 1")
	}
	if in.Status == 0 && in.IsDefault > 0 {
		return nil, gerror.New("禁用模型不能设置为默认模型")
	}
	if in.Capability == "" {
		in.Capability = "image-edit"
	}

	providerItem, err := getProviderRecordByID(ctx, uint64(in.ProviderId))
	if err != nil {
		return nil, err
	}
	if providerItem == nil {
		return nil, gerror.New("所属服务商不存在")
	}

	modelCols := dao.AiModel.Columns()
	exists, err := dao.AiModel.Ctx(ctx).
		Where(modelCols.ProviderId, in.ProviderId).
		Where(modelCols.ModelKey, in.ModelKey).
		Where(fmt.Sprintf("%s IS NULL", modelCols.DeletedAt)).
		WhereNot(modelCols.Id, in.Id).
		Count()
	if err != nil {
		return nil, err
	}
	if exists > 0 {
		return nil, gerror.Newf("模型标识已存在: %s/%s", providerItem.ProviderKey, in.ModelKey)
	}

	now := gtime.Now()
	data := g.Map{
		modelCols.ProviderId:  in.ProviderId,
		modelCols.ModelKey:    in.ModelKey,
		modelCols.ModelName:   in.ModelName,
		modelCols.Description: in.Description,
		modelCols.Capability:  in.Capability,
		modelCols.Status:      in.Status,
		modelCols.IsDefault:   in.IsDefault,
		modelCols.Sort:        in.Sort,
		modelCols.ConfigJson:  nullableJSONString(in.ConfigJson),
		modelCols.UpdatedAt:   now,
	}

	var savedID int64
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if in.Id > 0 {
			count, err := tx.Model(dao.AiModel.Table()).
				Where(modelCols.Id, in.Id).
				Where(fmt.Sprintf("%s IS NULL", modelCols.DeletedAt)).
				Count()
			if err != nil {
				return err
			}
			if count == 0 {
				return gerror.New("AI 模型不存在")
			}
			_, err = tx.Model(dao.AiModel.Table()).Data(data).Where(modelCols.Id, in.Id).Update()
			if err != nil {
				return err
			}
			savedID = in.Id
		} else {
			data[modelCols.CreatedAt] = now
			insertID, err := tx.Model(dao.AiModel.Table()).Data(data).InsertAndGetId()
			if err != nil {
				return err
			}
			savedID = insertID
		}

		if in.IsDefault > 0 {
			_, err := tx.Model(dao.AiModel.Table()).Data(g.Map{modelCols.IsDefault: 0}).
				Where(modelCols.ProviderId, in.ProviderId).
				WhereNot(modelCols.Id, savedID).
				Update()
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &dto.TryOnModelSaveOutput{Id: savedID}, nil
}

func (s *sTryOn) DeleteModel(ctx context.Context, in dto.TryOnModelDeleteInput) (out *dto.TryOnModelDeleteOutput, err error) {
	if in.Id <= 0 {
		return nil, gerror.New("模型ID不能为空")
	}

	modelCols := dao.AiModel.Columns()
	now := gtime.Now()

	count, err := dao.AiModel.Ctx(ctx).
		Where(modelCols.Id, in.Id).
		Where(fmt.Sprintf("%s IS NULL", modelCols.DeletedAt)).
		Count()
	if err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, gerror.New("AI 模型不存在")
	}

	_, err = dao.AiModel.Ctx(ctx).Data(g.Map{
		modelCols.DeletedAt: now,
		modelCols.UpdatedAt: now,
	}).
		Where(modelCols.Id, in.Id).
		Where(fmt.Sprintf("%s IS NULL", modelCols.DeletedAt)).
		Update()
	if err != nil {
		return nil, err
	}

	return &dto.TryOnModelDeleteOutput{Id: in.Id}, nil
}

func (s *sTryOn) GetUserManageList(ctx context.Context, in dto.TryOnUserManageListInput) (out *dto.TryOnUserManageListOutput, err error) {
	page := in.Page
	if page <= 0 {
		page = 1
	}
	pageSize := in.PageSize
	if pageSize <= 0 {
		pageSize = 12
	}
	if pageSize > 50 {
		pageSize = 50
	}

	in.Search = strings.TrimSpace(in.Search)

	userCols := dao.Users.Columns()
	taskCols := dao.AiTryOnTask.Columns()
	walletCols := dao.WalletAccounts.Columns()

	buildUserManageQuery := func() *gdb.Model {
		query := dao.Users.Ctx(ctx).
			Where(fmt.Sprintf("%s IS NULL", userCols.DeletedAt))

		if in.Search != "" {
			keyword := "%" + in.Search + "%"
			query = query.Where(
				fmt.Sprintf("(%s LIKE ? OR %s LIKE ?)", userCols.Name, userCols.Email),
				keyword,
				keyword,
			)
		}

		return query
	}

	total, err := buildUserManageQuery().Count()
	if err != nil {
		return nil, err
	}

	var users []*entity.Users
	err = buildUserManageQuery().
		OrderDesc(userCols.CreatedAt).
		OrderDesc(userCols.Id).
		Page(page, pageSize).
		Scan(&users)
	if err != nil {
		return nil, err
	}

	type taskCountRow struct {
		UserId    string `json:"user_id"`
		TaskCount int    `json:"task_count"`
	}
	var taskCounts []*taskCountRow
	userUuids := make([]string, 0, len(users))
	for _, item := range users {
		if item == nil || strings.TrimSpace(item.Uuid) == "" {
			continue
		}
		userUuids = append(userUuids, item.Uuid)
	}

	if len(userUuids) > 0 {
		err = dao.AiTryOnTask.Ctx(ctx).
			Fields(fmt.Sprintf("%s AS user_id", taskCols.UserId), "COUNT(1) AS task_count").
			Where(fmt.Sprintf("%s IS NULL", taskCols.DeletedAt)).
			WhereIn(taskCols.UserId, userUuids).
			Group(taskCols.UserId).
			Scan(&taskCounts)
		if err != nil {
			return nil, err
		}
	}

	taskCountMap := make(map[string]int, len(taskCounts))
	for _, item := range taskCounts {
		if item == nil {
			continue
		}
		taskCountMap[item.UserId] = item.TaskCount
	}

	type walletBalanceRow struct {
		UserId  string `json:"user_id"`
		Balance int64  `json:"balance"`
	}
	var walletBalances []*walletBalanceRow
	if len(userUuids) > 0 {
		err = dao.WalletAccounts.Ctx(ctx).
			Fields(fmt.Sprintf("%s AS user_id", walletCols.UserId), walletCols.Balance).
			Where(fmt.Sprintf("%s IS NULL", walletCols.DeletedAt)).
			WhereIn(walletCols.UserId, userUuids).
			Scan(&walletBalances)
		if err != nil {
			return nil, err
		}
	}

	pointsMap := make(map[string]int64, len(walletBalances))
	for _, item := range walletBalances {
		if item == nil {
			continue
		}
		pointsMap[item.UserId] = item.Balance
	}

	list := make([]*dto.TryOnUserManageItemOutput, 0, len(users))
	for _, item := range users {
		if item == nil {
			continue
		}
		list = append(list, &dto.TryOnUserManageItemOutput{
			Uuid:       item.Uuid,
			Name:       item.Name,
			Email:      item.Email,
			Avatar:     item.Avatar,
			IsDisabled: item.IsDisabled > 0,
			Points:     pointsMap[item.Uuid],
			TaskCount:  taskCountMap[item.Uuid],
			CreatedAt:  formatTime(item.CreatedAt),
			UpdatedAt:  formatTime(item.UpdatedAt),
		})
	}

	return &dto.TryOnUserManageListOutput{
		List:     list,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (s *sTryOn) UpdateUserDisabled(ctx context.Context, in dto.TryOnUpdateUserDisabledInput) (out *dto.TryOnUpdateUserDisabledOutput, err error) {
	in.UserUuid = strings.TrimSpace(in.UserUuid)
	if in.UserUuid == "" {
		return nil, gerror.New("用户UUID不能为空")
	}
	if !isValidBinaryFlag(in.IsDisabled) {
		return nil, gerror.New("禁用状态仅支持 0 或 1")
	}

	userCols := dao.Users.Columns()
	var user entity.Users
	err = dao.Users.Ctx(ctx).
		Where(userCols.Uuid, in.UserUuid).
		Where(fmt.Sprintf("%s IS NULL", userCols.DeletedAt)).
		Limit(1).
		Scan(&user)
	if err != nil {
		return nil, err
	}
	if user.Id == 0 {
		return nil, gerror.New("用户不存在")
	}
	if in.IsDisabled > 0 && authctx.IsRootEmail(user.Email) {
		return nil, gerror.New("Root 用户不支持被禁用")
	}

	_, err = dao.Users.Ctx(ctx).Data(g.Map{
		userCols.IsDisabled: in.IsDisabled,
		userCols.UpdatedAt:  gtime.Now(),
	}).
		Where(userCols.Uuid, in.UserUuid).
		Where(fmt.Sprintf("%s IS NULL", userCols.DeletedAt)).
		Update()
	if err != nil {
		return nil, err
	}

	return &dto.TryOnUpdateUserDisabledOutput{UserUuid: in.UserUuid, IsDisabled: in.IsDisabled > 0}, nil
}

func (s *sTryOn) UpdateUserPoints(ctx context.Context, in dto.TryOnUpdateUserPointsInput) (out *dto.TryOnUpdateUserPointsOutput, err error) {
	in.UserUuid = strings.TrimSpace(in.UserUuid)
	if in.UserUuid == "" {
		return nil, gerror.New("用户UUID不能为空")
	}
	if in.Points < 0 {
		return nil, gerror.New("积分不能小于0")
	}

	userCols := dao.Users.Columns()
	var user entity.Users
	err = dao.Users.Ctx(ctx).
		Where(userCols.Uuid, in.UserUuid).
		Where(fmt.Sprintf("%s IS NULL", userCols.DeletedAt)).
		Limit(1).
		Scan(&user)
	if err != nil {
		return nil, err
	}
	if user.Id == 0 {
		return nil, gerror.New("用户不存在")
	}

	now := gtime.Now()
	operatorUuid := authctx.GetUserUuid(ctx)
	walletCols := dao.WalletAccounts.Columns()
	ledgerCols := dao.WalletLedger.Columns()

	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, err = tx.Model(dao.WalletAccounts.Table()).InsertIgnore(g.Map{
			walletCols.UserId:    in.UserUuid,
			walletCols.Balance:   0,
			walletCols.CreatedAt: now,
			walletCols.UpdatedAt: now,
		})
		if err != nil {
			return err
		}

		type walletRow struct {
			Balance int64 `json:"balance"`
		}
		var wallet *walletRow
		if err = tx.Model(dao.WalletAccounts.Table()).
			Where(walletCols.UserId, in.UserUuid).
			Where(fmt.Sprintf("%s IS NULL", walletCols.DeletedAt)).
			LockUpdate().
			Fields(walletCols.Balance).
			Limit(1).
			Scan(&wallet); err != nil {
			return err
		}
		if wallet == nil {
			return gerror.New("用户钱包不存在")
		}

		balanceBefore := wallet.Balance
		balanceAfter := in.Points
		delta := balanceAfter - balanceBefore
		if delta == 0 {
			return nil
		}

		if delta > 0 {
			_, err = tx.Model(dao.WalletAccounts.Table()).
				Where(walletCols.UserId, in.UserUuid).
				Where(fmt.Sprintf("%s IS NULL", walletCols.DeletedAt)).
				Increment(walletCols.Balance, delta)
		} else {
			_, err = tx.Model(dao.WalletAccounts.Table()).
				Where(walletCols.UserId, in.UserUuid).
				Where(fmt.Sprintf("%s IS NULL", walletCols.DeletedAt)).
				Decrement(walletCols.Balance, -delta)
		}
		if err != nil {
			return err
		}

		direction := consts.WalletDirectionCredit
		amount := delta
		if delta < 0 {
			direction = consts.WalletDirectionDebit
			amount = -delta
		}

		_, err = tx.Model(dao.WalletLedger.Table()).Insert(g.Map{
			ledgerCols.OrderNo:       uuid.Must(uuid.NewV7()).String(),
			ledgerCols.UserId:        in.UserUuid,
			ledgerCols.ChangeType:    consts.WalletChangeTypeAdminAdjust,
			ledgerCols.Direction:     direction,
			ledgerCols.Amount:        amount,
			ledgerCols.BalanceBefore: balanceBefore,
			ledgerCols.BalanceAfter:  balanceAfter,
			ledgerCols.BizType:       consts.WalletBizTypeAdminAdjust,
			ledgerCols.BizId:         operatorUuid,
			ledgerCols.CreatedAt:     now,
			ledgerCols.UpdatedAt:     now,
		})
		return err
	})
	if err != nil {
		return nil, err
	}

	return &dto.TryOnUpdateUserPointsOutput{UserUuid: in.UserUuid, Points: in.Points}, nil
}

func (s *sTryOn) GetMyWalletLedgerList(ctx context.Context, in dto.TryOnWalletLedgerListInput) (out *dto.TryOnWalletLedgerListOutput, err error) {
	in.UserUuid = strings.TrimSpace(in.UserUuid)
	if in.UserUuid == "" {
		return nil, gerror.New("用户UUID不能为空")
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

	ledgerCols := dao.WalletLedger.Columns()
	buildLedgerQuery := func() *gdb.Model {
		return dao.WalletLedger.Ctx(ctx).
			Where(ledgerCols.UserId, in.UserUuid).
			Where(fmt.Sprintf("%s IS NULL", ledgerCols.DeletedAt))
	}

	total, err := buildLedgerQuery().Count()
	if err != nil {
		return nil, err
	}

	var ledgers []*entity.WalletLedger
	err = buildLedgerQuery().
		OrderDesc(ledgerCols.CreatedAt).
		OrderDesc(ledgerCols.Id).
		Page(page, pageSize).
		Scan(&ledgers)
	if err != nil {
		return nil, err
	}

	list := make([]*dto.TryOnWalletLedgerItemOutput, 0, len(ledgers))
	for _, item := range ledgers {
		if item == nil {
			continue
		}
		list = append(list, &dto.TryOnWalletLedgerItemOutput{
			OrderNo:       item.OrderNo,
			ChangeType:    item.ChangeType,
			Direction:     item.Direction,
			Amount:        item.Amount,
			BalanceBefore: item.BalanceBefore,
			BalanceAfter:  item.BalanceAfter,
			BizType:       item.BizType,
			BizId:         item.BizId,
			CreatedAt:     formatTime(item.CreatedAt),
		})
	}

	return &dto.TryOnWalletLedgerListOutput{
		List:     list,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (s *sTryOn) GetTaskManageList(ctx context.Context, in dto.TryOnTaskManageListInput) (out *dto.TryOnTaskManageListOutput, err error) {
	page := in.Page
	if page <= 0 {
		page = 1
	}
	pageSize := in.PageSize
	if pageSize <= 0 {
		pageSize = 12
	}
	if pageSize > 50 {
		pageSize = 50
	}

	in.Status = strings.TrimSpace(in.Status)
	in.Search = strings.TrimSpace(in.Search)
	if in.Status != "" && !isValidTaskStatus(in.Status) {
		return nil, gerror.New("非法任务状态")
	}

	taskCols := dao.AiTryOnTask.Columns()
	userCols := dao.Users.Columns()

	buildTaskManageQuery := func() *gdb.Model {
		query := dao.AiTryOnTask.Ctx(ctx).
			LeftJoin(
				fmt.Sprintf("%s u", dao.Users.Table()),
				fmt.Sprintf("u.%s=%s.%s AND u.%s IS NULL", userCols.Uuid, dao.AiTryOnTask.Table(), taskCols.UserId, userCols.DeletedAt),
			).
			Where(fmt.Sprintf("%s.%s IS NULL", dao.AiTryOnTask.Table(), taskCols.DeletedAt))

		if in.Status != "" {
			query = query.Where(fmt.Sprintf("%s.%s", dao.AiTryOnTask.Table(), taskCols.Status), in.Status)
		}
		if in.Search != "" {
			keyword := "%" + in.Search + "%"
			query = query.Where(
				fmt.Sprintf("(%s.%s LIKE ? OR u.%s LIKE ? OR u.%s LIKE ?)", dao.AiTryOnTask.Table(), taskCols.TaskNo, userCols.Name, userCols.Email),
				keyword,
				keyword,
				keyword,
			)
		}

		return query
	}

	countModel := buildTaskManageQuery()
	total, err := countModel.Count()
	if err != nil {
		return nil, err
	}

	var rows []struct {
		entity.AiTryOnTask
		UserUuid       string `json:"user_uuid"`
		UserName       string `json:"user_name"`
		UserEmail      string `json:"user_email"`
		UserAvatar     string `json:"user_avatar"`
		UserIsDisabled int    `json:"user_is_disabled"`
	}

	query := buildTaskManageQuery()

	err = query.Fields(
		fmt.Sprintf("%s.*", dao.AiTryOnTask.Table()),
		fmt.Sprintf("u.%s AS user_uuid", userCols.Uuid),
		fmt.Sprintf("u.%s AS user_name", userCols.Name),
		fmt.Sprintf("u.%s AS user_email", userCols.Email),
		fmt.Sprintf("u.%s AS user_avatar", userCols.Avatar),
		fmt.Sprintf("u.%s AS user_is_disabled", userCols.IsDisabled),
	).
		OrderDesc(fmt.Sprintf("%s.%s", dao.AiTryOnTask.Table(), taskCols.Id)).
		Page(page, pageSize).
		Scan(&rows)
	if err != nil {
		return nil, err
	}

	list := make([]*dto.TryOnTaskManageItemOutput, 0, len(rows))
	for _, item := range rows {
		var user *dto.TryOnTaskManageUserOutput
		if strings.TrimSpace(item.UserUuid) != "" {
			user = &dto.TryOnTaskManageUserOutput{
				Uuid:       item.UserUuid,
				Name:       item.UserName,
				Email:      item.UserEmail,
				Avatar:     item.UserAvatar,
				IsDisabled: item.UserIsDisabled > 0,
			}
		}

		list = append(list, &dto.TryOnTaskManageItemOutput{
			TaskNo:           item.TaskNo,
			Status:           item.Status,
			Prompt:           item.Prompt,
			ProviderKey:      item.ProviderKey,
			ModelKey:         item.ModelKey,
			GarmentType:      item.GarmentType,
			FitPriority:      item.FitPriority,
			Strength:         int(item.Strength),
			ModelImageName:   item.ModelImageName,
			ModelImageUrl:    item.ModelImageUrl,
			GarmentImageName: item.GarmentImageName,
			GarmentImageUrl:  item.GarmentImageUrl,
			ResultImageName:  item.ResultImageName,
			ResultImageUrl:   item.ResultImageUrl,
			ResultSummary:    item.ResultSummary,
			FailReason:       item.FailReason,
			FinishedAt:       formatTime(item.FinishedAt),
			CreatedAt:        formatTime(item.CreatedAt),
			UpdatedAt:        formatTime(item.UpdatedAt),
			User:             user,
		})
	}

	return &dto.TryOnTaskManageListOutput{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

func (s *sTryOn) DeleteManageTask(ctx context.Context, in dto.TryOnTaskManageDeleteInput) (out *dto.TryOnTaskManageDeleteOutput, err error) {
	in.TaskNo = strings.TrimSpace(in.TaskNo)
	if in.TaskNo == "" {
		return nil, gerror.New("任务编号不能为空")
	}

	taskCols := dao.AiTryOnTask.Columns()
	assetCols := dao.AiTryOnAsset.Columns()
	now := gtime.Now()

	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var task entity.AiTryOnTask
		if err := tx.Model(dao.AiTryOnTask.Table()).
			Where(taskCols.TaskNo, in.TaskNo).
			Where(fmt.Sprintf("%s IS NULL", taskCols.DeletedAt)).
			Limit(1).
			Scan(&task); err != nil {
			return err
		}
		if task.Id == 0 {
			return gerror.New("试衣任务不存在")
		}

		if _, err := tx.Model(dao.AiTryOnTask.Table()).Data(g.Map{
			taskCols.DeletedAt: now,
			taskCols.UpdatedAt: now,
		}).
			Where(taskCols.Id, task.Id).
			Where(fmt.Sprintf("%s IS NULL", taskCols.DeletedAt)).
			Update(); err != nil {
			return err
		}

		_, err := tx.Model(dao.AiTryOnAsset.Table()).Data(g.Map{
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

	return &dto.TryOnTaskManageDeleteOutput{TaskNo: in.TaskNo}, nil
}

func getProviderRecordByID(ctx context.Context, providerID uint64) (*entity.AiProvider, error) {
	if providerID == 0 {
		return nil, nil
	}
	providerCols := dao.AiProvider.Columns()
	var provider entity.AiProvider
	err := dao.AiProvider.Ctx(ctx).
		Where(providerCols.Id, providerID).
		Where(fmt.Sprintf("%s IS NULL", providerCols.DeletedAt)).
		Limit(1).
		Scan(&provider)
	if err != nil {
		return nil, err
	}
	if provider.Id == 0 {
		return nil, nil
	}
	return &provider, nil
}

func normalizeConfigJSON(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}
	if !json.Valid([]byte(value)) {
		return "", gerror.New("configJson 必须是合法 JSON")
	}
	return value, nil
}

func nullableJSONString(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return value
}

func isValidEnableStatus(value int) bool {
	return value == 0 || value == 1
}

func isValidBinaryFlag(value int) bool {
	return value == 0 || value == 1
}
