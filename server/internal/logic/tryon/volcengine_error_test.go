package tryon

import (
	"errors"
	"testing"

	arkmodel "github.com/volcengine/volcengine-go-sdk/service/arkruntime/model"
)

func TestNewVolcengineTryOnErrorFromRequestErrorJSON(t *testing.T) {
	reqErr := &arkmodel.RequestError{
		HTTPStatusCode: 400,
		Err:            errors.New(`Error code: 400 - {"code":"InvalidParameter.UnsupportedImageFormat","message":"Invalid base64 image_url.","request_id":"req-json-1"}`),
	}

	err := newVolcengineTryOnError("task-001", "volcengine", reqErr, nil)
	if err.Code != "InvalidParameter.UnsupportedImageFormat" {
		t.Fatalf("expected code to be parsed, got %q", err.Code)
	}
	if err.RequestID != "req-json-1" {
		t.Fatalf("expected request id req-json-1, got %q", err.RequestID)
	}
	if err.UserMessage != "图片格式不支持，请上传 JPG、JPEG 或 PNG 格式的图片后重试。" {
		t.Fatalf("unexpected user message: %q", err.UserMessage)
	}
	if resolveTryOnFailReason(err) != err.UserMessage {
		t.Fatalf("expected fail reason to use user message, got %q", resolveTryOnFailReason(err))
	}
	if getTryOnTaskNo(err) != "task-001" {
		t.Fatalf("expected task no task-001, got %q", getTryOnTaskNo(err))
	}
}

func TestNewVolcengineTryOnErrorFromResponseError(t *testing.T) {
	err := newVolcengineTryOnError("task-002", "volcengine", nil, &arkmodel.GenerateImagesError{
		Code:    "QuotaExceeded",
		Message: "quota exhausted",
	})

	if err.Code != "QuotaExceeded" {
		t.Fatalf("expected code QuotaExceeded, got %q", err.Code)
	}
	if err.UserMessage != "模型额度不足，请稍后重试或联系管理员充值额度。" {
		t.Fatalf("unexpected user message: %q", err.UserMessage)
	}
	if err.Cause == nil {
		t.Fatal("expected generated cause error")
	}
}

func TestWrapTryOnTaskError(t *testing.T) {
	wrapped := wrapTryOnTaskError(errors.New("boom"), "task-003")
	if resolveTryOnFailReason(wrapped) != "boom" {
		t.Fatalf("expected original error text, got %q", resolveTryOnFailReason(wrapped))
	}
	if getTryOnTaskNo(wrapped) != "task-003" {
		t.Fatalf("expected task no task-003, got %q", getTryOnTaskNo(wrapped))
	}
}
