package tryon

import (
	"strings"
	"testing"

	"server/internal/model/entity"
)

func TestBuildTryOnPromptAccessoryPreset(t *testing.T) {
	task := &entity.AiTryOnTask{
		GarmentType: "accessories",
		FitPriority: "balanced",
		Strength:    30,
		Prompt:      "Add it naturally to the model.",
	}

	prompt := buildTryOnPrompt(task)

	for _, expected := range []string{
		"Garment preset: Treat the reference as an accessory, not clothing.",
		"Fit priority preset: Balance product fidelity with natural wearing realism.",
		"Retention strength preset: Use adaptive product retention.",
		"Task metadata: garment type=accessories; fit priority=balanced; garment retention strength=30%; retention preset=adaptive.",
	} {
		if !strings.Contains(prompt, expected) {
			t.Fatalf("expected prompt to contain %q, got: %s", expected, prompt)
		}
	}
}

func TestBuildTryOnPromptHighFidelityPreset(t *testing.T) {
	task := &entity.AiTryOnTask{
		GarmentType: "outerwear",
		FitPriority: "fidelity",
		Strength:    88,
	}

	prompt := buildTryOnPrompt(task)

	for _, expected := range []string{
		"Garment preset: Treat the reference as outerwear.",
		"Fit priority preset: Prioritize product fidelity above all else.",
		"Retention strength preset: Use strong product retention.",
		"Additional user preference: none.",
	} {
		if !strings.Contains(prompt, expected) {
			t.Fatalf("expected prompt to contain %q, got: %s", expected, prompt)
		}
	}
}

func TestBuildTryOnPromptFullBodyPreset(t *testing.T) {
	task := &entity.AiTryOnTask{
		GarmentType: "full_body",
		FitPriority: "balanced",
		Strength:    76,
		Prompt:      "Keep the whole outfit cohesive.",
	}

	prompt := buildTryOnPrompt(task)

	for _, expected := range []string{
		"Garment preset: Treat the reference as a full-body outfit covering both upper-body and lower-body styling.",
		"Replace the top and bottom together as one coherent look",
		"Task metadata: garment type=full_body; fit priority=balanced; garment retention strength=76%; retention preset=medium.",
		"Additional user preference (lower priority, apply only when fully consistent with the rules above): Keep the whole outfit cohesive.",
	} {
		if !strings.Contains(prompt, expected) {
			t.Fatalf("expected prompt to contain %q, got: %s", expected, prompt)
		}
	}
}
