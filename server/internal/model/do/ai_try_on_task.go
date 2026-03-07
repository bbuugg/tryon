package do

import "github.com/gogf/gf/v2/frame/g"

type AiTryOnTask struct {
	g.Meta           `orm:"table:ai_try_on_task, do:true"`
	Id               interface{}
	TaskNo           interface{}
	UserId           interface{}
	Status           interface{}
	Prompt           interface{}
	ProviderKey      interface{}
	ModelKey         interface{}
	GarmentType      interface{}
	FitPriority      interface{}
	Strength         interface{}
	ModelImageName   interface{}
	ModelImageUrl    interface{}
	GarmentImageName interface{}
	GarmentImageUrl  interface{}
	ResultImageName  interface{}
	ResultImageUrl   interface{}
	ResultSummary    interface{}
	FailReason       interface{}
	FinishedAt       interface{}
	CreatedAt        interface{}
	UpdatedAt        interface{}
	DeletedAt        interface{}
}
