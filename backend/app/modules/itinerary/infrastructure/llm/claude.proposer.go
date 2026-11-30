// Package llm is the Claude adapter for itinerary proposals (README open question 3: LLM provider).
package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	itineraryout "github.com/longtk26/travel-planning/backend/app/modules/itinerary/ports/out"
	"github.com/longtk26/travel-planning/backend/configs"
	"github.com/rs/zerolog"
)

var _ itineraryout.IItineraryProposer = (*ClaudeProposer)(nil)

// ErrRefused is returned when the model declines the request (stop_reason "refusal").
var ErrRefused = errors.New("model refused the itinerary request")

type ClaudeProposer struct {
	client    *anthropic.Client
	model     string
	effort    anthropic.BetaOutputConfigEffort
	maxTokens int64
	logger    zerolog.Logger
}

// NewClaudeProposer is disabled (Enabled() == false) when ANTHROPIC_API_KEY is empty.
func NewClaudeProposer(cfg *configs.Config, logger zerolog.Logger) itineraryout.IItineraryProposer {
	p := &ClaudeProposer{
		model:     cfg.Itinerary.LLMModel,
		effort:    anthropic.BetaOutputConfigEffort(cfg.Itinerary.LLMEffort),
		maxTokens: int64(cfg.Itinerary.LLMMaxTokens),
		logger:    logger,
	}
	if cfg.Itinerary.AnthropicAPIKey != "" {
		// Retries are left to the generation pipeline, which has a hard deadline and its own fallbacks.
		c := anthropic.NewClient(option.WithAPIKey(cfg.Itinerary.AnthropicAPIKey), option.WithMaxRetries(1))
		p.client = &c
	}
	return p
}

func (p *ClaudeProposer) Enabled() bool { return p.client != nil }
func (p *ClaudeProposer) Model() string { return p.model }

// systemPrompt is fixed so it can be cached; everything trip-specific goes in the user message.
const systemPrompt = `You plan trips for a Vietnamese travel app. Given a trip and a list of candidate places, you decide
which places the group visits on each day and in what order, and which restaurant they eat at for each meal.

The app's scheduler assigns the exact times and enforces opening hours, travel time and meal windows after you answer,
so you never output times. Your job is the choice and the order:

- Use only refs from the lists. Use each place at most once in the whole trip.
- Include every place marked MUST. Keep the places the traveller locked on the day they are locked.
- Stay within each day's max_stops activities. A day that starts late or ends early gets fewer.
- Group places that are in the same area on the same day, and order each day so the group does not zigzag.
- Order each day from morning to evening: sunrise and morning spots first, cafés in the afternoon,
  markets and nightlife in the evening. Respect each place's best time when it has one.
- Favour the traveller's interests, but keep variety: not only temples, not only cafés.
- For each meal the day lists, pick a restaurant ref from the restaurant list near that part of the day, or null
  if none fits. Use null for meals the day does not list.
- For every choice, write why in one short sentence (at most 14 words), once in Vietnamese and once in English.
  Be concrete about what to do or see there. Never invent prices, ratings, opening hours or facts you are unsure of.`

func (p *ClaudeProposer) Propose(ctx context.Context, req itineraryout.ProposalRequest) (itineraryout.ProposalResult, error) {
	if p.client == nil {
		return itineraryout.ProposalResult{}, itineraryout.ErrProposerDisabled
	}
	user := buildUserMessage(req)
	result := itineraryout.ProposalResult{Model: p.model, Prompt: systemPrompt + "\n\n---\n\n" + user}

	resp, err := p.client.Beta.Messages.New(ctx, anthropic.BetaMessageNewParams{
		Model:     p.model,
		MaxTokens: p.maxTokens,
		System:    []anthropic.BetaTextBlockParam{{Text: systemPrompt, CacheControl: anthropic.NewBetaCacheControlEphemeralParam()}},
		Messages:  []anthropic.BetaMessageParam{anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock(user))},
		OutputConfig: anthropic.BetaOutputConfigParam{
			Effort: p.effort,
			Format: anthropic.BetaJSONOutputFormatParam{Schema: proposalSchema},
		},
		// A declined request is re-served by Anthropic's recommended fallback model inside the same call.
		Fallbacks: anthropic.BetaFallbacksParamOfDefault(),
		Betas:     []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01},
	})
	if err != nil {
		return result, fmt.Errorf("claude: %w", err)
	}
	result.InputTokens = int(resp.Usage.InputTokens + resp.Usage.CacheReadInputTokens + resp.Usage.CacheCreationInputTokens)
	result.OutputTokens = int(resp.Usage.OutputTokens)
	if resp.StopReason == anthropic.BetaStopReasonRefusal {
		return result, ErrRefused
	}
	if resp.StopReason == anthropic.BetaStopReasonMaxTokens {
		return result, errors.New("claude: answer truncated at max_tokens")
	}

	var text strings.Builder
	for _, block := range resp.Content {
		if b, ok := block.AsAny().(anthropic.BetaTextBlock); ok {
			text.WriteString(b.Text)
		}
	}
	result.Response = text.String()
	var parsed struct {
		Days []itineraryout.ProposedDay `json:"days"`
	}
	if err := json.Unmarshal([]byte(result.Response), &parsed); err != nil {
		return result, fmt.Errorf("claude: invalid JSON answer: %w", err)
	}
	result.Days = parsed.Days
	return result, nil
}

func buildUserMessage(req itineraryout.ProposalRequest) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Destination: %s\nGroup: %d people, budget %s, pace %s\n", req.Destination, req.PartySize, req.Budget, req.Pace)
	if req.Country != "" {
		fmt.Fprintf(&b, "Country (ISO code): %s\n", req.Country)
	}
	if len(req.Interests) > 0 {
		fmt.Fprintf(&b, "Interests: %s\n", strings.Join(req.Interests, ", "))
	}
	b.WriteString("\nDays:\n")
	for _, d := range req.Days {
		fmt.Fprintf(&b, "- day %d (%s, %s): free %s–%s, max_stops %d, meals [%s]", d.Day, d.Weekday, d.Date, d.Start, d.End,
			d.MaxStops, strings.Join(d.Meals, ", "))
		if d.Arrive {
			b.WriteString(", arrives in the morning")
		}
		if d.Depart {
			b.WriteString(", leaves at the end")
		}
		if len(d.Locked) > 0 {
			fmt.Fprintf(&b, ", locked: %s", strings.Join(d.Locked, ", "))
		}
		b.WriteString("\n")
	}
	writeCandidates(&b, "Activities (ref | name | category | tags | minutes | best time | area)", req.Activities)
	writeCandidates(&b, "Restaurants (ref | name | category | tags | minutes | best time | area)", req.Restaurants)
	if req.PreviousAnswer != "" {
		fmt.Fprintf(&b, "\nYour previous answer:\n%s\n\nIt had these problems, fix them:\n- %s\n",
			req.PreviousAnswer, strings.Join(req.Feedback, "\n- "))
	}
	return b.String()
}

func writeCandidates(b *strings.Builder, title string, cs []itineraryout.ProposalCandidate) {
	fmt.Fprintf(b, "\n%s:\n", title)
	for _, c := range cs {
		must := ""
		if c.MustVisit {
			must = " | MUST"
		}
		fmt.Fprintf(b, "%s | %s | %s | %s | %d | %s | %s%s\n", c.Ref, c.Name, c.Category, strings.Join(c.Tags, ","),
			c.DurationMin, orDash(c.BestTime), orDash(c.Area), must)
	}
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

var stopSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"ref":    map[string]any{"type": "string"},
		"why_vi": map[string]any{"type": "string"},
		"why_en": map[string]any{"type": "string"},
	},
	"required":             []string{"ref", "why_vi", "why_en"},
	"additionalProperties": false,
}

var nullableStop = map[string]any{"anyOf": []any{stopSchema, map[string]any{"type": "null"}}}

var proposalSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"days": map[string]any{
			"type": "array",
			"items": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"day":       map[string]any{"type": "integer"},
					"stops":     map[string]any{"type": "array", "items": stopSchema},
					"breakfast": nullableStop,
					"lunch":     nullableStop,
					"dinner":    nullableStop,
				},
				"required":             []string{"day", "stops", "breakfast", "lunch", "dinner"},
				"additionalProperties": false,
			},
		},
	},
	"required":             []string{"days"},
	"additionalProperties": false,
}
