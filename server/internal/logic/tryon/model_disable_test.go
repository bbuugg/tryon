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
			err: &tryOnUserFacingError{ProviderKey: consts.TryOnProviderKeyAliyunQwen, Code: "400-Arrearage"},
			want: true,
		},
		{
			name: "disable on free tier only code",
			err: &tryOnUserFacingError{ProviderKey: consts.TryOnProviderKeyAliyunQwen, Code: "403-AllocationQuota.FreeTierOnly"},
			want: true,
		},
		{
			name: "disable on free allocated quota message",
			err: &tryOnUserFacingError{ProviderKey: consts.TryOnProviderKeyAliyunQwen, Code: "429-Throttling.AllocationQuota", RawMessage: "Free allocated quota exceeded."},
			want: true,
		},
		{
			name: "disable on documented free tier exhausted message",
			err: &tryOnUserFacingError{ProviderKey: consts.TryOnProviderKeyAliyunQwen, RawMessage: "The free tier of the model has been exhausted. If you wish to continue access the model on a paid basis, please disable the \"use free tier only\" mode in the management console."},
			want: true,
		},
		{
			name: "do not disable on generic throttling",
			err: &tryOnUserFacingError{ProviderKey: consts.TryOnProviderKeyAliyunQwen, Code: "429-Throttling"},
			want: false,
		},
		{
			name: "do not disable on tps tpm throttling",
			err: &tryOnUserFacingError{ProviderKey: consts.TryOnProviderKeyAliyunQwen, Code: "429-Throttling.AllocationQuota", RawMessage: "Allocated quota exceeded, please increase your quota limit./ You exceeded your current quota, please check your plan and billing details."},
			want: false,
		},
		{
			name: "do not disable on insufficient quota alias when it means throttling",
			err: &tryOnUserFacingError{ProviderKey: consts.TryOnProviderKeyAliyunQwen, Code: "insufficient_quota"},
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
		name string
		code string
		want bool
	}{
		{name: "quota exceeded", code: "QuotaExceeded", want: true},
		{name: "insufficient balance", code: "InsufficientBalance", want: true},
		{name: "account balance insufficient", code: "AccountBalanceInsufficient", want: true},
		{name: "rate limit exceeded", code: "RateLimitExceeded", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := &tryOnUserFacingError{ProviderKey: consts.TryOnProviderKeyVolcengine, Code: tt.code}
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