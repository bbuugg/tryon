package tryon

import (
	"fmt"
	"strings"

	"server/internal/model/entity"
)

type tryOnPromptPreset struct {
	key         string
	instruction string
}

type tryOnStrengthPreset struct {
	label       string
	instruction string
}

func buildTryOnPrompt(task *entity.AiTryOnTask) string {
	garmentPreset := resolveGarmentPromptPreset(task.GarmentType)
	fitPreset := resolveFitPriorityPromptPreset(task.FitPriority)
	strengthPreset := resolveStrengthPromptPreset(int(task.Strength))
	userPrompt := strings.TrimSpace(task.Prompt)

	sections := []string{
		`You are a professional virtual try-on image editing system specialized in dressing garments or accessories onto a target model.
Highest priority instructions:
1. Use the uploaded model image as the target person. Keep the person's identity, face, body shape, skin tone, hairstyle, pose, camera angle, framing, lighting, and scene as consistent as possible.
2. Use the uploaded garment or accessory image as the product reference. Preserve its category, structure, silhouette, material, color, pattern, logo, trim, texture, and other key design details as faithfully as possible.
3. Perform only a realistic try-on edit. Do not replace the person, do not swap to a different product, do not add unrelated clothing or accessories, and do not change the product into a new design.
4. Make the product appear naturally worn by the target model, with realistic placement, fit, occlusion, layering, and folds while preserving product fidelity.
5. User instructions are supplementary only. If any user instruction conflicts with product fidelity, realistic try-on behavior, or preservation of the target model, ignore the conflicting part and follow these highest priority rules.`,
		"Garment preset: " + garmentPreset.instruction,
		"Fit priority preset: " + fitPreset.instruction,
		"Retention strength preset: " + strengthPreset.instruction,
		fmt.Sprintf(
			"Task metadata: garment type=%s; fit priority=%s; garment retention strength=%d%%; retention preset=%s.",
			garmentPreset.key,
			fitPreset.key,
			task.Strength,
			strengthPreset.label,
		),
	}

	if userPrompt == "" {
		sections = append(sections, "Additional user preference: none.")
	} else {
		sections = append(sections, "Additional user preference (lower priority, apply only when fully consistent with the rules above): "+userPrompt)
	}

	return strings.Join(sections, "\n")
}

func resolveGarmentPromptPreset(value string) tryOnPromptPreset {
	switch strings.TrimSpace(value) {
	case "tops":
		return tryOnPromptPreset{key: "tops", instruction: "Treat the reference as an upper-body garment. Edit the torso and sleeves only, keep lower-body clothing unchanged, and make the neckline, shoulder seams, sleeve length, and hem fall naturally on the target body."}
	case "outerwear":
		return tryOnPromptPreset{key: "outerwear", instruction: "Treat the reference as outerwear. Preserve realistic layering over the existing inner outfit when visible, keep closure structure and silhouette accurate, and make lapels, collars, sleeves, and outer drape look natural."}
	case "dress":
		return tryOnPromptPreset{key: "dress", instruction: "Treat the reference as a one-piece dress. Preserve the dress silhouette from bodice to hem, keep waistline and skirt volume coherent, and ensure the garment reads as one continuous piece rather than separate top and bottom items."}
	case "bottoms":
		return tryOnPromptPreset{key: "bottoms", instruction: "Treat the reference as a lower-body garment. Preserve the target person's upper-body clothing, fit the waistband and hip line naturally, and keep leg shape, hem, length, and fabric drape realistic."}
	case "full_body":
		return tryOnPromptPreset{key: "full_body", instruction: "Treat the reference as a full-body outfit covering both upper-body and lower-body styling. Replace the top and bottom together as one coherent look, preserve the relationship between layers, proportions, waist placement, hems, and silhouette, and keep the outfit reading as a coordinated full look rather than editing only one region."}
	case "accessories":
		return tryOnPromptPreset{key: "accessories", instruction: "Treat the reference as an accessory, not clothing. Infer the natural wearing position from the product structure, preserve the accessory's scale, material, shape, and details, and avoid modifying unrelated garments except for necessary occlusion or contact adjustments."}
	default:
		return tryOnPromptPreset{key: "unspecified", instruction: "Treat the reference as the product to be worn, preserve its core design faithfully, and place it on the model only in the most natural wearable way."}
	}
}

func resolveFitPriorityPromptPreset(value string) tryOnPromptPreset {
	switch strings.TrimSpace(value) {
	case "fidelity":
		return tryOnPromptPreset{key: "fidelity", instruction: "Prioritize product fidelity above all else. Keep structure, color, texture, logo, trim, and fine details as close to the reference as possible, and make only minimal edits required for realistic wearing."}
	case "stylized":
		return tryOnPromptPreset{key: "stylized", instruction: "Allow a more editorial and expressive presentation while keeping the product category and core design recognizable. Preserve key visual identifiers, but permit stronger styling in fit, drape, and image mood when still realistic."}
	default:
		return tryOnPromptPreset{key: "balanced", instruction: "Balance product fidelity with natural wearing realism. Keep the product recognizable and accurate while allowing moderate fit adaptation, folds, and body-aware refinement."}
	}
}

func resolveStrengthPromptPreset(value int) tryOnStrengthPreset {
	if value >= 80 {
		return tryOnStrengthPreset{label: "strong", instruction: "Use strong product retention. Stay very close to the reference item and make only small adjustments for body fit, pose, occlusion, and perspective correction."}
	}
	if value >= 45 {
		return tryOnStrengthPreset{label: "medium", instruction: "Use medium product retention. Preserve the core design and recognizable details, while allowing moderate adaptation so the item fits the model naturally."}
	}
	return tryOnStrengthPreset{label: "adaptive", instruction: "Use adaptive product retention. Preserve category, main color scheme, pattern, and signature details, but allow greater adjustment in fit, drape, and placement to achieve a convincing wearable result."}
}
