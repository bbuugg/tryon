package tryon

import "server/api/tryon"

type ControllerV1 struct{}

func NewV1() tryon.ITryonV1 {
	return &ControllerV1{}
}
