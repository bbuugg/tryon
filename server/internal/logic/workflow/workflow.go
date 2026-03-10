package workflow

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/grand"

	"server/internal/consts"
	"server/internal/dao"
	"server/internal/dto"
	"server/internal/model/entity"
	"server/internal/service"
)

type sWorkflow struct{}

func New() *sWorkflow { return &sWorkflow{} }

func init() { service.RegisterWorkflow(New()) }

func (s *sWorkflow) UploadFile(ctx context.Context, in dto.WorkflowUploadFileInput) (out *dto.WorkflowUploadFileOutput, err error) {
	in.AssetType = strings.TrimSpace(in.AssetType)
	if !isValidWorkflowAssetType(in.AssetType) {
		return nil, gerror.New("非法素材类型")
	}
	request := g.RequestFromCtx(ctx)
	if request == nil {
		return nil, gerror.New("请求上下文不存在")
	}
	file := request.GetUploadFile("file")
	if err = validateWorkflowImageUpload(file); err != nil {
		return nil, err
	}
	uploadRoot := strings.TrimRight(g.Cfg().MustGet(ctx, "app.uploadDir", "resource/public/uploads").String(), "\\/")
	datePath := gtime.Now().Format("Ymd")
	saveDir := filepath.Join(uploadRoot, datePath)
	if err = os.MkdirAll(saveDir, 0o755); err != nil {
		return nil, gerror.Wrap(err, "创建上传目录失败")
	}
	savedName, err := file.Save(saveDir, true)
	if err != nil {
		return nil, gerror.Wrap(err, "保存上传文件失败")
	}
	urlPrefix := "/" + strings.Trim(strings.ReplaceAll(g.Cfg().MustGet(ctx, "app.uploadUrlPrefix", "/uploads").String(), "\\", "/"), "/")
	return &dto.WorkflowUploadFileOutput{
		AssetType: in.AssetType,
		FileName:  savedName,
		FileUrl:   fmt.Sprintf("%s/%s/%s", urlPrefix, datePath, savedName),
	}, nil
}

func (s *sWorkflow) GetProviderOptions(ctx context.Context) (out *dto.WorkflowProviderCatalogOutput, err error) {
	result, err := service.TryOn().GetProviderOptions(ctx)
	if err != nil {
		return nil, err
	}
	return &dto.WorkflowProviderCatalogOutput{List: result.List}, nil
}

func (s *sWorkflow) CreateTask(ctx context.Context, in dto.WorkflowTaskCreateInput) (out *dto.WorkflowTaskCreateOutput, err error) {
	in.UserUuid = strings.TrimSpace(in.UserUuid)
	in.WorkflowSnapshotJson = strings.TrimSpace(in.WorkflowSnapshotJson)
	in.CompiledPlanJson = strings.TrimSpace(in.CompiledPlanJson)
	if in.UserUuid == "" {
		return nil, gerror.New("请先登录")
	}
	if err = validateWorkflowTaskCreateInput(in); err != nil {
		return nil, err
	}
	tryOnOut, err := service.TryOn().CreateTask(ctx, dto.TryOnTaskCreateInput{
		UserUuid:         in.UserUuid,
		Prompt:           in.Prompt,
		ProviderKey:      in.ProviderKey,
		ModelKey:         in.ModelKey,
		GarmentType:      in.GarmentType,
		FitPriority:      in.FitPriority,
		Strength:         in.Strength,
		ModelImageName:   in.ModelImageName,
		ModelImageUrl:    in.ModelImageUrl,
		GarmentImageName: in.GarmentImageName,
		GarmentImageUrl:  in.GarmentImageUrl,
	})
	if err != nil {
		return nil, err
	}
	workflowTaskNo := generateWorkflowTaskNo()
	cols := dao.AiWorkflowTask.Columns()
	now := gtime.Now()
	_, err = dao.AiWorkflowTask.Ctx(ctx).Data(g.Map{
		cols.TaskNo:               workflowTaskNo,
		cols.UserId:               in.UserUuid,
		cols.Status:               tryOnOut.Status,
		cols.TryOnTaskNo:          tryOnOut.TaskNo,
		cols.Prompt:               in.Prompt,
		cols.ProviderKey:          in.ProviderKey,
		cols.ModelKey:             in.ModelKey,
		cols.GarmentType:          in.GarmentType,
		cols.FitPriority:          in.FitPriority,
		cols.Strength:             in.Strength,
		cols.ModelImageName:       in.ModelImageName,
		cols.ModelImageUrl:        in.ModelImageUrl,
		cols.GarmentImageName:     in.GarmentImageName,
		cols.GarmentImageUrl:      in.GarmentImageUrl,
		cols.WorkflowSnapshotJson: in.WorkflowSnapshotJson,
		cols.CompiledPlanJson:     in.CompiledPlanJson,
		cols.IsPublic:             0,
		cols.CreatedAt:            now,
		cols.UpdatedAt:            now,
	}).Insert()
	if err != nil {
		return nil, err
	}
	return &dto.WorkflowTaskCreateOutput{TaskNo: workflowTaskNo, TryOnTaskNo: tryOnOut.TaskNo, Status: tryOnOut.Status}, nil
}

func (s *sWorkflow) GetTaskDetail(ctx context.Context, in dto.WorkflowTaskDetailInput) (out *dto.WorkflowTaskDetailOutput, err error) {
	in.TaskNo = strings.TrimSpace(in.TaskNo)
	in.UserUuid = strings.TrimSpace(in.UserUuid)
	if in.UserUuid == "" {
		return nil, gerror.New("请先登录")
	}
	workflowTask, err := getWorkflowTaskByTaskNo(ctx, in.TaskNo)
	if err != nil {
		return nil, err
	}
	if workflowTask == nil || workflowTask.UserId != in.UserUuid {
		return nil, gerror.New("工作流任务不存在")
	}
	return loadWorkflowTaskDetailOutput(ctx, workflowTask)
}

func (s *sWorkflow) GetPublicTaskDetail(ctx context.Context, in dto.WorkflowPublicTaskDetailInput) (out *dto.WorkflowTaskDetailOutput, err error) {
	in.TaskNo = strings.TrimSpace(in.TaskNo)
	workflowTask, err := getWorkflowTaskByTaskNo(ctx, in.TaskNo)
	if err != nil {
		return nil, err
	}
	if workflowTask == nil || workflowTask.IsPublic == 0 {
		return nil, gerror.New("分享内容不存在或未公开")
	}
	return loadWorkflowTaskDetailOutput(ctx, workflowTask)
}

func validateWorkflowTaskCreateInput(in dto.WorkflowTaskCreateInput) error {
	var snapshot any
	if in.WorkflowSnapshotJson == "" {
		return gerror.New("工作流快照不能为空")
	}
	if err := json.Unmarshal([]byte(in.WorkflowSnapshotJson), &snapshot); err != nil {
		return gerror.New("工作流快照格式非法")
	}
	var plan any
	if in.CompiledPlanJson == "" {
		return gerror.New("执行计划不能为空")
	}
	if err := json.Unmarshal([]byte(in.CompiledPlanJson), &plan); err != nil {
		return gerror.New("执行计划格式非法")
	}
	return nil
}

func validateWorkflowImageUpload(file *ghttp.UploadFile) error {
	if file == nil {
		return gerror.New("请上传图片文件")
	}
	if file.Size > 10*1024*1024 {
		return gerror.New("图片大小不能超过10MB")
	}
	contentType := strings.ToLower(file.Header.Get("Content-Type"))
	if contentType != "" && !strings.HasPrefix(contentType, "image/") {
		return gerror.New("仅支持图片文件上传")
	}
	ext := strings.ToLower(filepath.Ext(file.Filename))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".webp":
		return nil
	default:
		if strings.HasPrefix(contentType, "image/") {
			return nil
		}
		return gerror.New("仅支持 jpg/jpeg/png/webp 图片")
	}
}

func isValidWorkflowAssetType(value string) bool {
	switch value {
	case "model", "garment", "input":
		return true
	default:
		return false
	}
}

func generateWorkflowTaskNo() string {
	return fmt.Sprintf("wf%s%04d", gtime.Now().Format("YmdHis"), grand.N(0, 10000))
}

func getWorkflowTaskByTaskNo(ctx context.Context, taskNo string) (*entity.AiWorkflowTask, error) {
	if taskNo == "" {
		return nil, gerror.New("任务编号不能为空")
	}
	cols := dao.AiWorkflowTask.Columns()
	var task entity.AiWorkflowTask
	err := dao.AiWorkflowTask.Ctx(ctx).
		Where(cols.TaskNo, taskNo).
		Where(fmt.Sprintf("%s IS NULL", cols.DeletedAt)).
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

func getTryOnTaskByTaskNo(ctx context.Context, taskNo string) (*entity.AiTryOnTask, error) {
	cols := dao.AiTryOnTask.Columns()
	var task entity.AiTryOnTask
	err := dao.AiTryOnTask.Ctx(ctx).
		Where(cols.TaskNo, taskNo).
		Where(fmt.Sprintf("%s IS NULL", cols.DeletedAt)).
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

func loadTryOnTaskAssets(ctx context.Context, taskId uint64) ([]*entity.AiTryOnAsset, error) {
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

func getTryOnTaskQueueInfo(ctx context.Context, task *entity.AiTryOnTask) (queuePosition, aheadCount int, err error) {
	if task == nil || task.Status != consts.TryOnTaskStatusPending {
		return 0, 0, nil
	}
	cols := dao.AiTryOnTask.Columns()
	aheadCount, err = dao.AiTryOnTask.Ctx(ctx).
		WhereIn(cols.Status, g.Slice{consts.TryOnTaskStatusPending, consts.TryOnTaskStatusProcessing}).
		Where(fmt.Sprintf("%s IS NULL", cols.DeletedAt)).
		Where(fmt.Sprintf("%s < ?", cols.Id), task.Id).
		Count()
	if err != nil {
		return 0, 0, err
	}
	return aheadCount + 1, aheadCount, nil
}

func loadWorkflowTaskDetailOutput(ctx context.Context, workflowTask *entity.AiWorkflowTask) (*dto.WorkflowTaskDetailOutput, error) {
	if workflowTask == nil || workflowTask.Id == 0 {
		return nil, gerror.New("工作流任务不存在")
	}
	tryOnTask, err := getTryOnTaskByTaskNo(ctx, workflowTask.TryOnTaskNo)
	if err != nil {
		return nil, err
	}
	if tryOnTask == nil {
		return nil, gerror.New("关联试衣任务不存在")
	}
	assets, err := loadTryOnTaskAssets(ctx, tryOnTask.Id)
	if err != nil {
		return nil, err
	}
	queuePosition, aheadCount, err := getTryOnTaskQueueInfo(ctx, tryOnTask)
	if err != nil {
		return nil, err
	}
	assetOutputs := make([]*dto.WorkflowTaskAssetOutput, 0, len(assets))
	for _, item := range assets {
		assetOutputs = append(assetOutputs, &dto.WorkflowTaskAssetOutput{AssetType: item.AssetType, FileName: item.FileName, FileUrl: item.FileUrl})
	}
	return &dto.WorkflowTaskDetailOutput{
		TaskNo:               workflowTask.TaskNo,
		TryOnTaskNo:          workflowTask.TryOnTaskNo,
		Status:               tryOnTask.Status,
		Prompt:               workflowTask.Prompt,
		ProviderKey:          workflowTask.ProviderKey,
		ModelKey:             workflowTask.ModelKey,
		GarmentType:          workflowTask.GarmentType,
		FitPriority:          workflowTask.FitPriority,
		Strength:             int(workflowTask.Strength),
		ModelImageName:       workflowTask.ModelImageName,
		ModelImageUrl:        workflowTask.ModelImageUrl,
		GarmentImageName:     workflowTask.GarmentImageName,
		GarmentImageUrl:      workflowTask.GarmentImageUrl,
		ResultImageName:      tryOnTask.ResultImageName,
		ResultImageUrl:       tryOnTask.ResultImageUrl,
		ResultSummary:        tryOnTask.ResultSummary,
		FailReason:           tryOnTask.FailReason,
		IsPublic:             workflowTask.IsPublic > 0,
		FinishedAt:           formatTime(tryOnTask.FinishedAt),
		CreatedAt:            formatTime(workflowTask.CreatedAt),
		UpdatedAt:            formatTime(tryOnTask.UpdatedAt),
		QueuePosition:        queuePosition,
		AheadCount:           aheadCount,
		Assets:               assetOutputs,
		WorkflowSnapshotJson: workflowTask.WorkflowSnapshotJson,
		CompiledPlanJson:     workflowTask.CompiledPlanJson,
	}, nil
}

func formatTime(value *gtime.Time) string {
	if value == nil || value.IsZero() {
		return ""
	}
	return value.Format("Y-m-d H:i:s")
}
