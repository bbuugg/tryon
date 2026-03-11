package passport

import "testing"

func TestNormalizeInviteCode(t *testing.T) {
	if got := normalizeInviteCode(" ab-c_123 \n"); got != "ABC123" {
		t.Fatalf("unexpected invite code: %q", got)
	}
}

func TestGenerateInviteCode(t *testing.T) {
	if got := generateInviteCode("550e8400-e29b-41d4-a716-446655440000"); got != "550E8400E29B41D4A716446655440000" {
		t.Fatalf("unexpected generated invite code: %q", got)
	}
}

func TestBuildInviteLink(t *testing.T) {
	link := buildInviteLink("https://tryon.example.com/invite", "ab-c123")
	if link != "https://tryon.example.com/invite?invite_code=ABC123" {
		t.Fatalf("unexpected invite link: %q", link)
	}
}

func TestResolveRegisterBonusAmount(t *testing.T) {
	if got := resolveRegisterBonusAmount(""); got != 500 {
		t.Fatalf("unexpected default bonus amount: %d", got)
	}
	if got := resolveRegisterBonusAmount("inviter-uuid"); got != 1000 {
		t.Fatalf("unexpected invited bonus amount: %d", got)
	}
}

func TestResolveInviterRewardAmount(t *testing.T) {
	if got := resolveInviterRewardAmount(""); got != 0 {
		t.Fatalf("unexpected inviter reward amount for empty inviter: %d", got)
	}
	if got := resolveInviterRewardAmount("inviter-uuid"); got != 500 {
		t.Fatalf("unexpected inviter reward amount: %d", got)
	}
}
