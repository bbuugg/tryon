package tryon

import (
	"errors"
	"testing"

	arkmodel "github.com/volcengine/volcengine-go-sdk/service/arkruntime/model"
)

func TestNewVolcengineTryOnErrorFromRequestErrorJSON(t *testing.T) {
	reqErr := &arkmodel.RequestError{
		HTTPStatusCode: 400,
		Err:            errors.New(`Error code: 400 - {"code":"InvalidImageURL.InvalidFormat","message":"Invalid base64 image url","request_id":"req-json-1"}`),
	}

	err := newVolcengineTryOnError("task-001", "volcengine", reqErr, nil)
	if err.Code != "InvalidImageURL.InvalidFormat" {
		t.Fatalf("expected code to be parsed, got %q", err.Code)
	}
	if err.RequestID != "req-json-1" {
		t.Fatalf("expected request id req-json-1, got %q", err.RequestID)
	}
	if err.UserMessage != "无法解析或处理图片，可能是 Base64 格式不正确、图片数据损坏或格式不支持。" {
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
		Message: "The request has exceeded the quota. Request ID: req-2",
	})

	if err.Code != "QuotaExceeded" {
		t.Fatalf("expected code QuotaExceeded, got %q", err.Code)
	}
	if err.UserMessage != "当前账号处于排队中状态的任务数已超过限制，请稍后重试。" {
		t.Fatalf("unexpected user message: %q", err.UserMessage)
	}
	if err.Cause == nil {
		t.Fatal("expected generated cause error")
	}
}

func TestNewVolcengineTryOnErrorUnknownCodeUsesDefaultMessage(t *testing.T) {
	err := newVolcengineTryOnError("task-003", "volcengine", nil, &arkmodel.GenerateImagesError{
		Code:    "UnknownCode",
		Message: "unknown error",
	})

	if err.UserMessage != defaultVolcengineUserMessage {
		t.Fatalf("expected default user message, got %q", err.UserMessage)
	}
}

func TestTryOnUserFacingErrorErrorUsesGeneratePrefix(t *testing.T) {
	err := &tryOnUserFacingError{
		ProviderKey: "volcengine",
		TaskNo:      "task-004",
		Code:        "AuthenticationError",
		RawMessage:  "The API key or AK/SK in the request is missing or invalid.",
		Cause:       errors.New("boom"),
	}

	if got := err.Error(); got != "generate failed (provider=volcengine, taskNo=task-004, code=AuthenticationError, message=The API key or AK/SK in the request is missing or invalid., err=boom)" {
		t.Fatalf("unexpected error string: %q", got)
	}
}

func TestWrapTryOnTaskError(t *testing.T) {
	wrapped := wrapTryOnTaskError(errors.New("boom"), "task-005")
	if resolveTryOnFailReason(wrapped) != "boom" {
		t.Fatalf("expected original error text, got %q", resolveTryOnFailReason(wrapped))
	}
	if getTryOnTaskNo(wrapped) != "task-005" {
		t.Fatalf("expected task no task-005, got %q", getTryOnTaskNo(wrapped))
	}
}
