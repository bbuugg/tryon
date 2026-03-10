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

type WorkflowTaskCreateInput struct {
	UserUuid             string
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

type WorkflowTaskCreateOutput struct {
	TaskNo      string
	TryOnTaskNo string
	Status      string
}

type WorkflowTaskDetailInput struct {
	TaskNo   string
	UserUuid string
}

type WorkflowPublicTaskDetailInput struct {
	TaskNo string
}

type WorkflowTaskAssetOutput struct {
	AssetType string
	FileName  string
	FileUrl   string
}

type WorkflowTaskDetailOutput struct {
	TaskNo               string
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
	Assets               []*WorkflowTaskAssetOutput
	WorkflowSnapshotJson string
	CompiledPlanJson     string
}