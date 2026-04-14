package workflow

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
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

type workflowSnapshotPayload struct {
	Nodes []workflowSnapshotNode `json:"nodes"`
	Edges []workflowSnapshotEdge `json:"edges"`
}

type workflowSnapshotNode struct {
	Id   string                   `json:"id"`
	Data workflowSnapshotNodeData `json:"data"`
}

type workflowSnapshotNodeData struct {
	Binding string          `json:"binding"`
	Kind    string          `json:"kind"`
	Config  json.RawMessage `json:"config"`
}

type workflowSnapshotEdge struct {
	Id     string `json:"id"`
	Source string `json:"source"`
	Target string `json:"target"`
}

type workflowCompiledPlanPayload struct {
	ActiveNodeIds  []string `json:"activeNodeIds"`
	OrderedNodeIds []string `json:"orderedNodeIds"`
}

type workflowTaskRecord struct {
	TaskKey             string
	TaskName            string
	Binding             string
	TaskType            string
	SortOrder           int
	ConfigJson          string
	PrivateConfigJson   string
	PredecessorTaskKeys []string
	SuccessorTaskKeys   []string
}

type workflowDefinitionEdgeRow struct {
	EdgeKey   string
	Source    string
	Target    string
	SortOrder int
}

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

func (s *sWorkflow) SaveDefinition(ctx context.Context, in dto.WorkflowDefinitionSaveInput) (out *dto.WorkflowDefinitionSaveOutput, err error) {
	in.UserUuid = strings.TrimSpace(in.UserUuid)
	in.WorkflowNo = strings.TrimSpace(in.WorkflowNo)
	in.Name = strings.TrimSpace(in.Name)
	in.Description = strings.TrimSpace(in.Description)
	in.Category = strings.TrimSpace(in.Category)
	in.WorkflowSnapshotJson = strings.TrimSpace(in.WorkflowSnapshotJson)
	in.CompiledPlanJson = strings.TrimSpace(in.CompiledPlanJson)
	if in.UserUuid == "" {
		return nil, gerror.New("请先登录")
	}
	snapshot, plan, err := validateWorkflowPayload(in.WorkflowSnapshotJson, in.CompiledPlanJson)
	if err != nil {
		return nil, err
	}
	workflowNo := in.WorkflowNo
	if workflowNo == "" {
		workflowNo = generateWorkflowNo()
	}
	name := in.Name
	if name == "" {
		name = buildCompatWorkflowName("")
	}
	definitionTasks := buildWorkflowTaskRecords(snapshot, plan, false)
	edgeRows := buildWorkflowDefinitionEdgeRows(snapshot)
	now := gtime.Now()
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		workflow, innerErr := getWorkflowByNoForUserTx(ctx, tx, workflowNo, in.UserUuid)
		if innerErr != nil && !errors.Is(innerErr, sql.ErrNoRows) {
			return innerErr
		}
		workflowCols := dao.AiWorkflow.Columns()
		workflowId := uint64(0)
		if workflow == nil {
			_, innerErr = tx.Model(dao.AiWorkflow.Table()).Data(g.Map{
				workflowCols.WorkflowNo:  workflowNo,
				workflowCols.UserId:      in.UserUuid,
				workflowCols.Name:        name,
				workflowCols.Description: in.Description,
				workflowCols.Category:    in.Category,
				workflowCols.Status:      "enabled",
				workflowCols.CreatedAt:   now,
				workflowCols.UpdatedAt:   now,
			}).Insert()
			if innerErr != nil {
				return innerErr
			}
			workflow, innerErr = getWorkflowByNoForUserTx(ctx, tx, workflowNo, in.UserUuid)
			if innerErr != nil {
				return innerErr
			}
			if workflow == nil {
				return gerror.New("保存工作流定义失败")
			}
			workflowId = workflow.Id
		} else {
			workflowId = workflow.Id
			_, innerErr = tx.Model(dao.AiWorkflow.Table()).Data(g.Map{
				workflowCols.Name:        name,
				workflowCols.Description: in.Description,
				workflowCols.Category:    in.Category,
				workflowCols.Status:      "enabled",
				workflowCols.UpdatedAt:   now,
			}).Where(workflowCols.Id, workflowId).Update()
			if innerErr != nil {
				return innerErr
			}
		}

		definitionCols := dao.AiWorkflowDefinitionTask.Columns()
		if _, innerErr = tx.Model(dao.AiWorkflowDefinitionTask.Table()).Where(definitionCols.WorkflowId, workflowId).Delete(); innerErr != nil {
			return innerErr
		}
		edgeCols := dao.AiWorkflowEdge.Columns()
		if _, innerErr = tx.Model(dao.AiWorkflowEdge.Table()).Where(edgeCols.WorkflowId, workflowId).Delete(); innerErr != nil {
			return innerErr
		}

		if len(definitionTasks) > 0 {
			rows := make([]g.Map, 0, len(definitionTasks))
			for _, item := range definitionTasks {
				rows = append(rows, g.Map{
					definitionCols.WorkflowId:        workflowId,
					definitionCols.TaskKey:           item.TaskKey,
					definitionCols.TaskName:          item.TaskName,
					definitionCols.Binding:           item.Binding,
					definitionCols.TaskType:          item.TaskType,
					definitionCols.SortOrder:         item.SortOrder,
					definitionCols.ConfigJson:        item.ConfigJson,
					definitionCols.PrivateConfigJson: item.PrivateConfigJson,
					definitionCols.CreatedAt:         now,
					definitionCols.UpdatedAt:         now,
				})
			}
			if _, innerErr = tx.Model(dao.AiWorkflowDefinitionTask.Table()).Data(rows).Insert(); innerErr != nil {
				return innerErr
			}
		}

		if len(edgeRows) > 0 {
			rows := make([]g.Map, 0, len(edgeRows))
			for _, item := range edgeRows {
				rows = append(rows, g.Map{
					edgeCols.WorkflowId:    workflowId,
					edgeCols.EdgeKey:       item.EdgeKey,
					edgeCols.SourceTaskKey: item.Source,
					edgeCols.TargetTaskKey: item.Target,
					edgeCols.SortOrder:     item.SortOrder,
					edgeCols.CreatedAt:     now,
					edgeCols.UpdatedAt:     now,
				})
			}
			if _, innerErr = tx.Model(dao.AiWorkflowEdge.Table()).Data(rows).Insert(); innerErr != nil {
				return innerErr
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &dto.WorkflowDefinitionSaveOutput{WorkflowNo: workflowNo}, nil
}

func (s *sWorkflow) CreateRun(ctx context.Context, in dto.WorkflowRunCreateInput) (out *dto.WorkflowRunCreateOutput, err error) {
	in.UserUuid = strings.TrimSpace(in.UserUuid)
	in.WorkflowNo = strings.TrimSpace(in.WorkflowNo)
	in.WorkflowSnapshotJson = strings.TrimSpace(in.WorkflowSnapshotJson)
	in.CompiledPlanJson = strings.TrimSpace(in.CompiledPlanJson)
	if in.UserUuid == "" {
		return nil, gerror.New("请先登录")
	}
	if in.WorkflowNo == "" {
		return nil, gerror.New("工作流编号不能为空")
	}
	snapshot, plan, err := validateWorkflowPayload(in.WorkflowSnapshotJson, in.CompiledPlanJson)
	if err != nil {
		return nil, err
	}
	workflow, err := getWorkflowByNoForUser(ctx, in.WorkflowNo, in.UserUuid)
	if err != nil {
		return nil, err
	}
	if workflow == nil {
		return nil, gerror.New("工作流不存在")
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
	runNo := generateWorkflowRunNo()
	runTasks := buildWorkflowTaskRecords(snapshot, plan, true)
	now := gtime.Now()
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		runCols := dao.AiWorkflowRun.Columns()
		_, innerErr := tx.Model(dao.AiWorkflowRun.Table()).Data(g.Map{
			runCols.RunNo:                runNo,
			runCols.WorkflowId:           workflow.Id,
			runCols.WorkflowNo:           workflow.WorkflowNo,
			runCols.UserId:               in.UserUuid,
			runCols.Status:               tryOnOut.Status,
			runCols.TryOnTaskNo:          tryOnOut.TaskNo,
			runCols.Prompt:               in.Prompt,
			runCols.ProviderKey:          in.ProviderKey,
			runCols.ModelKey:             in.ModelKey,
			runCols.GarmentType:          in.GarmentType,
			runCols.FitPriority:          in.FitPriority,
			runCols.Strength:             in.Strength,
			runCols.ModelImageName:       in.ModelImageName,
			runCols.ModelImageUrl:        in.ModelImageUrl,
			runCols.GarmentImageName:     in.GarmentImageName,
			runCols.GarmentImageUrl:      in.GarmentImageUrl,
			runCols.WorkflowSnapshotJson: in.WorkflowSnapshotJson,
			runCols.CompiledPlanJson:     in.CompiledPlanJson,
			runCols.IsPublic:             0,
			runCols.CreatedAt:            now,
			runCols.UpdatedAt:            now,
		}).Insert()
		if innerErr != nil {
			return innerErr
		}
		runEntity, innerErr := getWorkflowRunByRunNoTx(ctx, tx, runNo)
		if innerErr != nil {
			return innerErr
		}
		if runEntity == nil {
			return gerror.New("创建工作流运行失败")
		}
		if len(runTasks) == 0 {
			return nil
		}
		runTaskCols := dao.AiWorkflowRunTask.Columns()
		rows := make([]g.Map, 0, len(runTasks))
		for _, item := range runTasks {
			rows = append(rows, g.Map{
				runTaskCols.RunId:                   runEntity.Id,
				runTaskCols.WorkflowId:              workflow.Id,
				runTaskCols.TaskKey:                 item.TaskKey,
				runTaskCols.TaskName:                item.TaskName,
				runTaskCols.Binding:                 item.Binding,
				runTaskCols.TaskType:                item.TaskType,
				runTaskCols.Status:                  resolveWorkflowRunTaskStatus(item.Binding, item.TaskType, tryOnOut.Status),
				runTaskCols.SortOrder:               item.SortOrder,
				runTaskCols.PredecessorTaskKeysJson: marshalStringSlice(item.PredecessorTaskKeys),
				runTaskCols.SuccessorTaskKeysJson:   marshalStringSlice(item.SuccessorTaskKeys),
				runTaskCols.ConfigJson:              item.ConfigJson,
				runTaskCols.PrivateConfigJson:       item.PrivateConfigJson,
				runTaskCols.TryOnTaskNo:             resolveWorkflowRunTaskTryOnTaskNo(item.Binding, item.TaskType, tryOnOut.TaskNo),
				runTaskCols.CreatedAt:               now,
				runTaskCols.UpdatedAt:               now,
			})
		}
		_, innerErr = tx.Model(dao.AiWorkflowRunTask.Table()).Data(rows).Insert()
		return innerErr
	})
	if err != nil {
		return nil, err
	}
	return &dto.WorkflowRunCreateOutput{
		WorkflowNo:  workflow.WorkflowNo,
		TaskNo:      runNo,
		TryOnTaskNo: tryOnOut.TaskNo,
		Status:      tryOnOut.Status,
	}, nil
}

func (s *sWorkflow) GetRunDetail(ctx context.Context, in dto.WorkflowRunDetailInput) (out *dto.WorkflowRunDetailOutput, err error) {
	in.TaskNo = strings.TrimSpace(in.TaskNo)
	in.UserUuid = strings.TrimSpace(in.UserUuid)
	if in.UserUuid == "" {
		return nil, gerror.New("请先登录")
	}
	run, err := getWorkflowRunByRunNo(ctx, in.TaskNo)
	if err != nil {
		return nil, err
	}
	if run == nil || run.UserId != in.UserUuid {
		return nil, gerror.New("工作流运行不存在")
	}
	return loadWorkflowRunDetailOutput(ctx, run)
}

func (s *sWorkflow) GetPublicRunDetail(ctx context.Context, in dto.WorkflowPublicRunDetailInput) (out *dto.WorkflowRunDetailOutput, err error) {
	in.TaskNo = strings.TrimSpace(in.TaskNo)
	run, err := getWorkflowRunByRunNo(ctx, in.TaskNo)
	if err != nil {
		return nil, err
	}
	if run == nil {
		return nil, gerror.New("分享内容不存在或未公开")
	}
	tryOnTask, err := getTryOnTaskByTaskNo(ctx, run.TryOnTaskNo)
	if err != nil {
		return nil, err
	}
	if run.IsPublic == 0 && (tryOnTask == nil || tryOnTask.IsPublic == 0) {
		return nil, gerror.New("分享内容不存在或未公开")
	}
	return loadWorkflowRunDetailOutput(ctx, run)
}

func (s *sWorkflow) CreateTask(ctx context.Context, in dto.WorkflowTaskCreateInput) (out *dto.WorkflowTaskCreateOutput, err error) {
	in.UserUuid = strings.TrimSpace(in.UserUuid)
	if in.UserUuid == "" {
		return nil, gerror.New("请先登录")
	}
	definitionOut, err := s.SaveDefinition(ctx, dto.WorkflowDefinitionSaveInput{
		UserUuid:             in.UserUuid,
		Name:                 buildCompatWorkflowName(in.Prompt),
		Description:          "从 AI 试衣页面自动保存的工作流定义",
		Category:             "ai-try-on",
		WorkflowSnapshotJson: in.WorkflowSnapshotJson,
		CompiledPlanJson:     in.CompiledPlanJson,
	})
	if err != nil {
		return nil, err
	}
	return s.CreateRun(ctx, dto.WorkflowRunCreateInput{
		UserUuid:             in.UserUuid,
		WorkflowNo:           definitionOut.WorkflowNo,
		Prompt:               in.Prompt,
		ProviderKey:          in.ProviderKey,
		ModelKey:             in.ModelKey,
		GarmentType:          in.GarmentType,
		FitPriority:          in.FitPriority,
		Strength:             in.Strength,
		ModelImageName:       in.ModelImageName,
		ModelImageUrl:        in.ModelImageUrl,
		GarmentImageName:     in.GarmentImageName,
		GarmentImageUrl:      in.GarmentImageUrl,
		WorkflowSnapshotJson: in.WorkflowSnapshotJson,
		CompiledPlanJson:     in.CompiledPlanJson,
	})
}

func (s *sWorkflow) GetTaskDetail(ctx context.Context, in dto.WorkflowTaskDetailInput) (out *dto.WorkflowTaskDetailOutput, err error) {
	return s.GetRunDetail(ctx, dto.WorkflowRunDetailInput(in))
}

func (s *sWorkflow) GetPublicTaskDetail(ctx context.Context, in dto.WorkflowPublicTaskDetailInput) (out *dto.WorkflowTaskDetailOutput, err error) {
	return s.GetPublicRunDetail(ctx, dto.WorkflowPublicRunDetailInput(in))
}

func validateWorkflowPayload(workflowSnapshotJson, compiledPlanJson string) (*workflowSnapshotPayload, *workflowCompiledPlanPayload, error) {
	if workflowSnapshotJson == "" {
		return nil, nil, gerror.New("工作流快照不能为空")
	}
	if compiledPlanJson == "" {
		return nil, nil, gerror.New("执行计划不能为空")
	}
	var snapshot workflowSnapshotPayload
	if err := json.Unmarshal([]byte(workflowSnapshotJson), &snapshot); err != nil {
		return nil, nil, gerror.New("工作流快照格式非法")
	}
	var plan workflowCompiledPlanPayload
	if err := json.Unmarshal([]byte(compiledPlanJson), &plan); err != nil {
		return nil, nil, gerror.New("执行计划格式非法")
	}
	if len(snapshot.Nodes) == 0 {
		return nil, nil, gerror.New("工作流快照中缺少任务节点")
	}
	return &snapshot, &plan, nil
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

func generateWorkflowNo() string {
	return fmt.Sprintf("wd%s%04d", gtime.Now().Format("YmdHis"), grand.N(0, 10000))
}

func generateWorkflowRunNo() string {
	return fmt.Sprintf("wf%s%04d", gtime.Now().Format("YmdHis"), grand.N(0, 10000))
}

func buildCompatWorkflowName(prompt string) string {
	prompt = strings.Join(strings.Fields(strings.TrimSpace(prompt)), " ")
	if prompt == "" {
		return "AI试衣工作流"
	}
	runes := []rune(prompt)
	if len(runes) > 18 {
		prompt = string(runes[:18]) + "..."
	}
	return "AI试衣工作流 - " + prompt
}

func getWorkflowByNoForUser(ctx context.Context, workflowNo, userUuid string) (*entity.AiWorkflow, error) {
	if workflowNo == "" || userUuid == "" {
		return nil, nil
	}
	cols := dao.AiWorkflow.Columns()
	var workflow *entity.AiWorkflow
	err := dao.AiWorkflow.Ctx(ctx).
		Where(cols.WorkflowNo, workflowNo).
		Where(cols.UserId, userUuid).
		Where(fmt.Sprintf("%s IS NULL", cols.DeletedAt)).
		Limit(1).
		Scan(&workflow)
	if err != nil {
		return nil, err
	}
	if workflow == nil || workflow.Id == 0 {
		return nil, nil
	}
	return workflow, nil
}

func getWorkflowByNoForUserTx(ctx context.Context, tx gdb.TX, workflowNo, userUuid string) (*entity.AiWorkflow, error) {
	if workflowNo == "" || userUuid == "" {
		return nil, nil
	}
	cols := dao.AiWorkflow.Columns()
	var workflow *entity.AiWorkflow
	err := tx.Model(dao.AiWorkflow.Table()).Ctx(ctx).
		Where(cols.WorkflowNo, workflowNo).
		Where(cols.UserId, userUuid).
		Where(fmt.Sprintf("%s IS NULL", cols.DeletedAt)).
		Limit(1).
		Scan(&workflow)
	if err != nil {
		return nil, err
	}
	if workflow == nil || workflow.Id == 0 {
		return nil, nil
	}
	return workflow, nil
}

func getWorkflowByID(ctx context.Context, workflowId uint64) (*entity.AiWorkflow, error) {
	if workflowId == 0 {
		return nil, nil
	}
	cols := dao.AiWorkflow.Columns()
	var workflow *entity.AiWorkflow
	err := dao.AiWorkflow.Ctx(ctx).
		Where(cols.Id, workflowId).
		Where(fmt.Sprintf("%s IS NULL", cols.DeletedAt)).
		Limit(1).
		Scan(&workflow)
	if err != nil {
		return nil, err
	}
	if workflow == nil || workflow.Id == 0 {
		return nil, nil
	}
	return workflow, nil
}

func getWorkflowRunByRunNo(ctx context.Context, runNo string) (*entity.AiWorkflowRun, error) {
	if runNo == "" {
		return nil, gerror.New("任务编号不能为空")
	}
	cols := dao.AiWorkflowRun.Columns()
	var run *entity.AiWorkflowRun
	err := dao.AiWorkflowRun.Ctx(ctx).
		Where(cols.RunNo, runNo).
		Where(fmt.Sprintf("%s IS NULL", cols.DeletedAt)).
		Limit(1).
		Scan(&run)
	if err != nil {
		return nil, err
	}
	if run == nil || run.Id == 0 {
		return nil, nil
	}
	return run, nil
}

func getWorkflowRunByRunNoTx(ctx context.Context, tx gdb.TX, runNo string) (*entity.AiWorkflowRun, error) {
	cols := dao.AiWorkflowRun.Columns()
	var run *entity.AiWorkflowRun
	err := tx.Model(dao.AiWorkflowRun.Table()).Ctx(ctx).
		Where(cols.RunNo, runNo).
		Where(fmt.Sprintf("%s IS NULL", cols.DeletedAt)).
		Limit(1).
		Scan(&run)
	if err != nil {
		return nil, err
	}
	if run == nil || run.Id == 0 {
		return nil, nil
	}
	return run, nil
}

func getWorkflowRunTasksByRunID(ctx context.Context, runId uint64) ([]*entity.AiWorkflowRunTask, error) {
	if runId == 0 {
		return []*entity.AiWorkflowRunTask{}, nil
	}
	cols := dao.AiWorkflowRunTask.Columns()
	var tasks []*entity.AiWorkflowRunTask
	err := dao.AiWorkflowRunTask.Ctx(ctx).
		Where(cols.RunId, runId).
		Where(fmt.Sprintf("%s IS NULL", cols.DeletedAt)).
		OrderAsc(cols.SortOrder).
		OrderAsc(cols.Id).
		Scan(&tasks)
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

func getTryOnTaskByTaskNo(ctx context.Context, taskNo string) (*entity.AiTryOnTask, error) {
	cols := dao.AiTryOnTask.Columns()
	var task *entity.AiTryOnTask
	err := dao.AiTryOnTask.Ctx(ctx).
		Where(cols.TaskNo, taskNo).
		Where(fmt.Sprintf("%s IS NULL", cols.DeletedAt)).
		Limit(1).
		Scan(&task)
	if err != nil {
		return nil, err
	}
	if task == nil || task.Id == 0 {
		return nil, nil
	}
	return task, nil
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

func getTryOnTaskQueueInfo(ctx context.Context, task *entity.AiTryOnTask, aiStatus string) (queuePosition, aheadCount int, err error) {
	if task == nil || aiStatus != consts.TryOnTaskStatusPending {
		return 0, 0, nil
	}
	tryCols := dao.AiTryOnTask.Columns()
	aiCols := dao.AiTask.Columns()
	tryTable := dao.AiTryOnTask.Table()
	aiTable := dao.AiTask.Table()
	aheadCount, err = dao.AiTryOnTask.Ctx(ctx).
		LeftJoin(aiTable, fmt.Sprintf("%s.%s=%s.%s", tryTable, tryCols.TaskNo, aiTable, aiCols.TaskNo)).
		WhereIn(fmt.Sprintf("%s.%s", aiTable, aiCols.Status), g.Slice{consts.TryOnTaskStatusPending, consts.TryOnTaskStatusProcessing}).
		Where(fmt.Sprintf("%s.%s IS NULL", tryTable, tryCols.DeletedAt)).
		Where(fmt.Sprintf("%s.%s < ?", tryTable, tryCols.Id), task.Id).
		Count()
	if err != nil {
		return 0, 0, err
	}
	return aheadCount + 1, aheadCount, nil
}

func loadWorkflowRunDetailOutput(ctx context.Context, run *entity.AiWorkflowRun) (*dto.WorkflowRunDetailOutput, error) {
	if run == nil || run.Id == 0 {
		return nil, gerror.New("工作流运行不存在")
	}
	workflow, err := getWorkflowByID(ctx, run.WorkflowId)
	if err != nil {
		return nil, err
	}
	runTasks, err := getWorkflowRunTasksByRunID(ctx, run.Id)
	if err != nil {
		return nil, err
	}
	tryOnTask, err := getTryOnTaskByTaskNo(ctx, run.TryOnTaskNo)
	if err != nil {
		return nil, err
	}
	status := run.Status
	finishedAt := run.FinishedAt
	isPublic := run.IsPublic > 0
	queuePosition := 0
	aheadCount := 0
	assetOutputs := make([]*dto.WorkflowRunAssetOutput, 0)
	resultImageName := ""
	resultImageUrl := ""
	resultSummary := ""
	failReason := ""
	updatedAt := run.UpdatedAt
	if tryOnTask != nil {
		aiTask, innerErr := service.AiTask().GetTask(ctx, tryOnTask.TaskNo)
		if innerErr != nil {
			return nil, innerErr
		}
		if aiTask != nil {
			status = aiTask.Status
			finishedAt = aiTask.FinishedAt
			failReason = aiTask.FailReason
		}
		updatedAt = tryOnTask.UpdatedAt
		isPublic = isPublic || tryOnTask.IsPublic > 0
		resultImageName = tryOnTask.ResultImageName
		resultImageUrl = tryOnTask.ResultImageUrl
		resultSummary = tryOnTask.ResultSummary
		assets, innerErr := loadTryOnTaskAssets(ctx, tryOnTask.Id)
		if innerErr != nil {
			return nil, innerErr
		}
		queuePosition, aheadCount, innerErr = getTryOnTaskQueueInfo(ctx, tryOnTask, status)
		if innerErr != nil {
			return nil, innerErr
		}
		assetOutputs = make([]*dto.WorkflowRunAssetOutput, 0, len(assets))
		for _, item := range assets {
			assetOutputs = append(assetOutputs, &dto.WorkflowRunAssetOutput{AssetType: item.AssetType, FileName: item.FileName, FileUrl: item.FileUrl})
		}
	}
	return &dto.WorkflowRunDetailOutput{
		TaskNo:               run.RunNo,
		WorkflowNo:           run.WorkflowNo,
		WorkflowName:         resolveWorkflowName(workflow),
		TryOnTaskNo:          run.TryOnTaskNo,
		Status:               status,
		Prompt:               run.Prompt,
		ProviderKey:          run.ProviderKey,
		ModelKey:             run.ModelKey,
		GarmentType:          run.GarmentType,
		FitPriority:          run.FitPriority,
		Strength:             int(run.Strength),
		ModelImageName:       run.ModelImageName,
		ModelImageUrl:        run.ModelImageUrl,
		GarmentImageName:     run.GarmentImageName,
		GarmentImageUrl:      run.GarmentImageUrl,
		ResultImageName:      resultImageName,
		ResultImageUrl:       resultImageUrl,
		ResultSummary:        resultSummary,
		FailReason:           failReason,
		IsPublic:             isPublic,
		FinishedAt:           formatTime(finishedAt),
		CreatedAt:            formatTime(run.CreatedAt),
		UpdatedAt:            formatTime(updatedAt),
		QueuePosition:        queuePosition,
		AheadCount:           aheadCount,
		Assets:               assetOutputs,
		WorkflowSnapshotJson: run.WorkflowSnapshotJson,
		CompiledPlanJson:     run.CompiledPlanJson,
		RunTasks:             buildRunTaskOutputs(runTasks, status, run.TryOnTaskNo),
	}, nil
}

func buildWorkflowTaskRecords(snapshot *workflowSnapshotPayload, plan *workflowCompiledPlanPayload, onlyActive bool) []workflowTaskRecord {
	if snapshot == nil {
		return nil
	}
	nodeMap := make(map[string]workflowSnapshotNode, len(snapshot.Nodes))
	includeSet := make(map[string]struct{}, len(snapshot.Nodes))
	activeSet := make(map[string]struct{}, len(plan.ActiveNodeIds))
	for _, nodeId := range normalizeStringSlice(plan.ActiveNodeIds) {
		activeSet[nodeId] = struct{}{}
	}
	for _, node := range snapshot.Nodes {
		nodeID := strings.TrimSpace(node.Id)
		if nodeID == "" {
			continue
		}
		node.Id = nodeID
		nodeMap[nodeID] = node
		if !onlyActive || len(activeSet) == 0 {
			includeSet[nodeID] = struct{}{}
			continue
		}
		if _, ok := activeSet[nodeID]; ok {
			includeSet[nodeID] = struct{}{}
		}
	}
	if len(includeSet) == 0 {
		return nil
	}
	predecessorMap := map[string][]string{}
	successorMap := map[string][]string{}
	for _, edge := range snapshot.Edges {
		source := strings.TrimSpace(edge.Source)
		target := strings.TrimSpace(edge.Target)
		if source == "" || target == "" {
			continue
		}
		if _, ok := includeSet[source]; !ok {
			continue
		}
		if _, ok := includeSet[target]; !ok {
			continue
		}
		successorMap[source] = append(successorMap[source], target)
		predecessorMap[target] = append(predecessorMap[target], source)
	}
	orderMap := map[string]int{}
	nextOrder := 1
	for _, nodeID := range normalizeStringSlice(plan.OrderedNodeIds) {
		if _, ok := includeSet[nodeID]; !ok {
			continue
		}
		if _, exists := orderMap[nodeID]; exists {
			continue
		}
		orderMap[nodeID] = nextOrder
		nextOrder++
	}
	for _, node := range snapshot.Nodes {
		nodeID := strings.TrimSpace(node.Id)
		if _, ok := includeSet[nodeID]; !ok {
			continue
		}
		if _, exists := orderMap[nodeID]; exists {
			continue
		}
		orderMap[nodeID] = nextOrder
		nextOrder++
	}
	list := make([]workflowTaskRecord, 0, len(includeSet))
	for nodeID := range includeSet {
		node := nodeMap[nodeID]
		configJson, privateConfigJson := splitWorkflowNodeConfig(node.Data.Config)
		binding := strings.TrimSpace(node.Data.Binding)
		taskType := strings.TrimSpace(node.Data.Kind)
		if taskType == "" {
			taskType = binding
		}
		list = append(list, workflowTaskRecord{
			TaskKey:             nodeID,
			TaskName:            resolveWorkflowTaskName(node),
			Binding:             binding,
			TaskType:            taskType,
			SortOrder:           orderMap[nodeID],
			ConfigJson:          configJson,
			PrivateConfigJson:   privateConfigJson,
			PredecessorTaskKeys: uniqueStrings(predecessorMap[nodeID]),
			SuccessorTaskKeys:   uniqueStrings(successorMap[nodeID]),
		})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].SortOrder == list[j].SortOrder {
			return list[i].TaskKey < list[j].TaskKey
		}
		return list[i].SortOrder < list[j].SortOrder
	})
	return list
}

func buildWorkflowDefinitionEdgeRows(snapshot *workflowSnapshotPayload) []workflowDefinitionEdgeRow {
	if snapshot == nil {
		return nil
	}
	nodeSet := make(map[string]struct{}, len(snapshot.Nodes))
	for _, node := range snapshot.Nodes {
		nodeID := strings.TrimSpace(node.Id)
		if nodeID != "" {
			nodeSet[nodeID] = struct{}{}
		}
	}
	rows := make([]workflowDefinitionEdgeRow, 0, len(snapshot.Edges))
	for index, edge := range snapshot.Edges {
		source := strings.TrimSpace(edge.Source)
		target := strings.TrimSpace(edge.Target)
		if source == "" || target == "" {
			continue
		}
		if _, ok := nodeSet[source]; !ok {
			continue
		}
		if _, ok := nodeSet[target]; !ok {
			continue
		}
		edgeKey := strings.TrimSpace(edge.Id)
		if edgeKey == "" {
			edgeKey = fmt.Sprintf("%s->%s", source, target)
		}
		rows = append(rows, workflowDefinitionEdgeRow{EdgeKey: edgeKey, Source: source, Target: target, SortOrder: index + 1})
	}
	return rows
}

func splitWorkflowNodeConfig(raw json.RawMessage) (configJson, privateConfigJson string) {
	privateConfigJson = normalizeRawJSON(raw)
	if privateConfigJson == "" {
		return "", ""
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		return "", privateConfigJson
	}
	if assetValue, ok := payload["asset"].(map[string]any); ok {
		sanitizedAsset := map[string]any{}
		if value := strings.TrimSpace(toString(assetValue["name"])); value != "" {
			sanitizedAsset["name"] = value
		}
		if value := strings.TrimSpace(toString(assetValue["uploadedFileName"])); value != "" {
			sanitizedAsset["uploadedFileName"] = value
		}
		if len(sanitizedAsset) == 0 {
			delete(payload, "asset")
		} else {
			payload["asset"] = sanitizedAsset
		}
	}
	configJson = normalizeJSONValue(payload)
	return configJson, privateConfigJson
}

func resolveWorkflowTaskName(node workflowSnapshotNode) string {
	if displayName := strings.TrimSpace(extractConfigDisplayName(node.Data.Config)); displayName != "" {
		return displayName
	}
	switch strings.TrimSpace(node.Data.Binding) {
	case "trigger":
		return "开始"
	case "model-asset":
		return "上传模特图"
	case "garment-asset":
		return "上传服饰图"
	case "engine":
		return "模型调用"
	case "prompt":
		return "提示词"
	case "output":
		return "最终输出"
	case "custom-upload":
		return "扩展上传节点"
	case "custom-text":
		return "扩展文本节点"
	case "custom-model-call":
		return "扩展模型节点"
	case "custom-output":
		return "扩展输出节点"
	default:
		if node.Id != "" {
			return node.Id
		}
		return "未命名任务"
	}
}

func buildRunTaskOutputs(items []*entity.AiWorkflowRunTask, runStatus, tryOnTaskNo string) []*dto.WorkflowRunTaskOutput {
	list := make([]*dto.WorkflowRunTaskOutput, 0, len(items))
	for _, item := range items {
		status := item.Status
		if status == "" {
			status = resolveWorkflowRunTaskStatus(item.Binding, item.TaskType, runStatus)
		}
		list = append(list, &dto.WorkflowRunTaskOutput{
			TaskKey:             item.TaskKey,
			DisplayName:         item.TaskName,
			Binding:             item.Binding,
			TaskType:            item.TaskType,
			Status:              status,
			SortOrder:           item.SortOrder,
			PredecessorTaskKeys: parseStringSlice(item.PredecessorTaskKeysJson),
			SuccessorTaskKeys:   parseStringSlice(item.SuccessorTaskKeysJson),
			TryOnTaskNo:         firstNonEmpty(item.TryOnTaskNo, resolveWorkflowRunTaskTryOnTaskNo(item.Binding, item.TaskType, tryOnTaskNo)),
		})
	}
	return list
}

func resolveWorkflowRunTaskStatus(binding, taskType, runStatus string) string {
	runStatus = strings.TrimSpace(runStatus)
	if runStatus == "" {
		runStatus = consts.TryOnTaskStatusPending
	}
	if isWorkflowExecutionTask(binding, taskType) {
		return runStatus
	}
	return consts.TryOnTaskStatusSucceeded
}

func resolveWorkflowRunTaskTryOnTaskNo(binding, taskType, tryOnTaskNo string) string {
	if isWorkflowExecutionTask(binding, taskType) {
		return strings.TrimSpace(tryOnTaskNo)
	}
	return ""
}

func isWorkflowExecutionTask(binding, taskType string) bool {
	binding = strings.TrimSpace(binding)
	taskType = strings.TrimSpace(taskType)
	return binding == "engine" || binding == "custom-model-call" || binding == "output" || binding == "custom-output" || taskType == "output"
}

func normalizeRawJSON(raw json.RawMessage) string {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return ""
	}
	var payload any
	if err := json.Unmarshal(raw, &payload); err != nil {
		return trimmed
	}
	return normalizeJSONValue(payload)
}

func normalizeJSONValue(value any) string {
	if value == nil {
		return ""
	}
	bytes, err := json.Marshal(value)
	if err != nil {
		return ""
	}
	text := strings.TrimSpace(string(bytes))
	if text == "" || text == "null" || text == "{}" {
		return ""
	}
	return text
}

func extractConfigDisplayName(raw json.RawMessage) string {
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		return ""
	}
	return toString(payload["displayName"])
}

func marshalStringSlice(values []string) string {
	bytes, err := json.Marshal(uniqueStrings(values))
	if err != nil {
		return "[]"
	}
	return string(bytes)
}

func parseStringSlice(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return []string{}
	}
	var values []string
	if err := json.Unmarshal([]byte(raw), &values); err != nil {
		return []string{}
	}
	return uniqueStrings(values)
}

func normalizeStringSlice(values []string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			result = append(result, value)
		}
	}
	return uniqueStrings(result)
}

func uniqueStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func resolveWorkflowName(workflow *entity.AiWorkflow) string {
	if workflow == nil {
		return ""
	}
	return workflow.Name
}

func toString(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return typed
	case fmt.Stringer:
		return typed.String()
	default:
		return fmt.Sprint(value)
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func formatTime(value *gtime.Time) string {
	if value == nil || value.IsZero() {
		return ""
	}
	return value.Format("Y-m-d H:i:s")
}
