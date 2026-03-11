package tryon

import (
	"testing"

	"server/internal/consts"
)

func TestShouldDisableTryOnModelOnError_AliyunQuotaCases(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{
			name: "disable on arrearage code",
			err:  &tryOnUserFacingError{ProviderKey: consts.TryOnProviderKeyAliyunQwen, Code: "400-Arrearage"},
			want: true,
		},
		{
			name: "disable on free tier only code",
			err:  &tryOnUserFacingError{ProviderKey: consts.TryOnProviderKeyAliyunQwen, Code: "403-AllocationQuota.FreeTierOnly"},
			want: true,
		},
		{
			name: "disable on free allocated quota message",
			err:  &tryOnUserFacingError{ProviderKey: consts.TryOnProviderKeyAliyunQwen, Code: "429-Throttling.AllocationQuota", RawMessage: "Free allocated quota exceeded."},
			want: true,
		},
		{
			name: "disable on documented free tier exhausted message",
			err:  &tryOnUserFacingError{ProviderKey: consts.TryOnProviderKeyAliyunQwen, RawMessage: "The free tier of the model has been exhausted. If you wish to continue access the model on a paid basis, please disable the \"use free tier only\" mode in the management console."},
			want: true,
		},
		{
			name: "do not disable on generic throttling",
			err:  &tryOnUserFacingError{ProviderKey: consts.TryOnProviderKeyAliyunQwen, Code: "429-Throttling"},
			want: false,
		},
		{
			name: "do not disable on tps tpm throttling",
			err:  &tryOnUserFacingError{ProviderKey: consts.TryOnProviderKeyAliyunQwen, Code: "429-Throttling.AllocationQuota", RawMessage: "Allocated quota exceeded, please increase your quota limit./ You exceeded your current quota, please check your plan and billing details."},
			want: false,
		},
		{
			name: "do not disable on insufficient quota alias when it means throttling",
			err:  &tryOnUserFacingError{ProviderKey: consts.TryOnProviderKeyAliyunQwen, Code: "insufficient_quota"},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := shouldDisableTryOnModelOnError(tt.err); got != tt.want {
				t.Fatalf("shouldDisableTryOnModelOnError() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestShouldDisableTryOnModelOnError_VolcengineQuotaCases(t *testing.T) {
	tests := []struct {
		name    string
		code    string
		message string
		want    bool
	}{
		{name: "disable on account overdue", code: "AccountOverdueError", want: true},
		{name: "disable on service overdue", code: "OperationDenied.ServiceOverdue", want: true},
		{name: "disable on set limit exceeded", code: "SetLimitExceeded", want: true},
		{name: "disable on free trial quota exhausted variant", code: "QuotaExceeded", message: "Your account free trial quota for the model has been exhausted.", want: true},
		{name: "disable on periodic usage quota exceeded variant", code: "QuotaExceeded", message: "You have exceeded the 5-hour/weekly/monthly usage quota.", want: true},
		{name: "do not disable on queued task quota exceeded variant", code: "QuotaExceeded", message: "The request has exceeded the quota. Request ID: req-2", want: false},
		{name: "do not disable on endpoint rpm rate limit", code: "RateLimitExceeded.EndpointRPMExceeded", want: false},
		{name: "do not disable on inflight batchsize exceeded", code: "InflightBatchsizeExceeded", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := &tryOnUserFacingError{ProviderKey: consts.TryOnProviderKeyVolcengine, Code: tt.code, RawMessage: tt.message}
			if got := shouldDisableTryOnModelOnError(err); got != tt.want {
				t.Fatalf("shouldDisableTryOnModelOnError() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestShouldDisableTryOnModelOnError_IgnoresUnknownErrors(t *testing.T) {
	if shouldDisableTryOnModelOnError(nil) {
		t.Fatal("expected nil error not to disable model")
	}
	if shouldDisableTryOnModelOnError(&tryOnTaskError{TaskNo: "task-001"}) {
		t.Fatal("expected non user-facing error not to disable model")
	}
	if shouldDisableTryOnModelOnError(&tryOnUserFacingError{ProviderKey: consts.TryOnProviderKeyOpenAI, Code: "insufficient_quota"}) {
		t.Fatal("expected unsupported provider not to disable model")
	}
}
