package entity

// GenerationLog records one generation attempt for quality review and LLM cost tracking (E2-S3).
// Prompts carry destination, trip parameters and place names only, never personal data.
type GenerationLog struct {
	TripID         *string
	Source         GenerationSource
	TemplateSlug   *string
	Model          *string
	Prompt         *string
	Response       *string
	InputTokens    int
	OutputTokens   int
	CostUsd        float64
	DurationMs     int
	RepairRounds   int
	Accepted       bool
	FallbackReason *string
	Issues         []string
}
