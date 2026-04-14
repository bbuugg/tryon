package dto

type WorkflowUploadFileInput struct {
	AssetType string
}

type WorkflowUploadFileOutput struct {
	AssetType string
	FileName  string
	FileUrl   string
}

type WorkflowProviderCatalogOutput struct {
	List []*TryOnProviderOptionOutput
}

type WorkflowDefinitionSaveInput struct {
	UserUuid             string
	WorkflowNo           string
	Name                 string
	Description          string
	Category             string
	WorkflowSnapshotJson string
	CompiledPlanJson     string
}

type WorkflowDefinitionSaveOutput struct {
	WorkflowNo string
}

type WorkflowRunCreateInput struct {
	UserUuid             string
	WorkflowNo           string
	Prompt               string
	ProviderKey          string
	ModelKey             string
	GarmentType          string
	FitPriority          string
	Strength             int
	ModelImageName       string
	ModelImageUrl        string
	GarmentImageName     string
	GarmentImageUrl      string
	WorkflowSnapshotJson string
	CompiledPlanJson     string
}

type WorkflowRunCreateOutput struct {
	WorkflowNo  string
	TaskNo      string
	TryOnTaskNo string
	Status      string
}

type WorkflowRunDetailInput struct {
	TaskNo   string
	UserUuid string
}

type WorkflowPublicRunDetailInput struct {
	TaskNo string
}

type WorkflowRunAssetOutput struct {
	AssetType string
	FileName  string
	FileUrl   string
}

type WorkflowRunTaskOutput struct {
	TaskKey             string
	DisplayName         string
	Binding             string
	TaskType            string
	Status              string
	SortOrder           int
	PredecessorTaskKeys []string
	SuccessorTaskKeys   []string
	TryOnTaskNo         string
}

type WorkflowRunDetailOutput struct {
	TaskNo               string
	WorkflowNo           string
	WorkflowName         string
	TryOnTaskNo          string
	Status               string
	Prompt               string
	ProviderKey          string
	ModelKey             string
	GarmentType          string
	FitPriority          string
	Strength             int
	ModelImageName       string
	ModelImageUrl        string
	GarmentImageName     string
	GarmentImageUrl      string
	ResultImageName      string
	ResultImageUrl       string
	ResultSummary        string
	FailReason           string
	IsPublic             bool
	FinishedAt           string
	CreatedAt            string
	UpdatedAt            string
	QueuePosition        int
	AheadCount           int
	Assets               []*WorkflowRunAssetOutput
	WorkflowSnapshotJson string
	CompiledPlanJson     string
	RunTasks             []*WorkflowRunTaskOutput
}

type WorkflowTaskCreateInput = WorkflowRunCreateInput

type WorkflowTaskCreateOutput = WorkflowRunCreateOutput

type WorkflowTaskDetailInput = WorkflowRunDetailInput

type WorkflowPublicTaskDetailInput = WorkflowPublicRunDetailInput

type WorkflowTaskAssetOutput = WorkflowRunAssetOutput

type WorkflowTaskDetailOutput = WorkflowRunDetailOutput
