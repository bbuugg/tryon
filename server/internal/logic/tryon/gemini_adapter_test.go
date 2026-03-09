package tryon

import "testing"

func TestBuildGeminiImageConfig(t *testing.T) {
	config, err := buildGeminiImageConfig(geminiModelConfig{AspectRatio: "16:9", ImageSize: "2k"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if config == nil {
		t.Fatal("expected config, got nil")
	}
	if config.AspectRatio != "16:9" {
		t.Fatalf("expected aspect ratio 16:9, got %s", config.AspectRatio)
	}
	if config.ImageSize != "2K" {
		t.Fatalf("expected image size 2K, got %s", config.ImageSize)
	}
}

func TestNormalizeGeminiImageSizeRejectsUnsupportedValue(t *testing.T) {
	_, err := normalizeGeminiImageSize("8k")
	if err == nil {
		t.Fatal("expected error for unsupported Gemini image size")
	}
}