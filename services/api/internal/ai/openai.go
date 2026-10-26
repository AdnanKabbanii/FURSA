package ai

import (
	"context"
	"fmt"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/responses"
	"github.com/openai/openai-go/v3/shared"
)

type openaiClient struct {
	c openai.Client
}

func newOpenAI(key string) *openaiClient {
	return &openaiClient{c: openai.NewClient(option.WithAPIKey(key), option.WithMaxRetries(2))}
}

func (o *openaiClient) complete(ctx context.Context, m Model, req Request) (Response, error) {
	format := responses.ResponseFormatTextConfigParamOfJSONSchema(req.SchemaName, req.Schema)
	format.OfJSONSchema.Strict = openai.Bool(true)
	resp, err := o.c.Responses.New(ctx, responses.ResponseNewParams{
		Model:           shared.ResponsesModel(m.APIModel),
		Instructions:    openai.String(req.System),
		Input:           responses.ResponseNewParamsInputUnion{OfString: openai.String(req.User)},
		MaxOutputTokens: openai.Int(req.MaxTokens),
		Reasoning:       shared.ReasoningParam{Effort: shared.ReasoningEffort(req.Effort)},
		Text:            responses.ResponseTextConfigParam{Format: format},
		// Do not retain prompts on the provider side; inputs may be private.
		Store: openai.Bool(false),
	})
	if err != nil {
		return Response{}, err
	}
	res := Response{
		Text:       resp.OutputText(),
		StopReason: string(resp.Status),
		Usage: Usage{
			InputTokens:     resp.Usage.InputTokens,
			CachedTokens:    resp.Usage.InputTokensDetails.CachedTokens,
			OutputTokens:    resp.Usage.OutputTokens,
			ReasoningTokens: resp.Usage.OutputTokensDetails.ReasoningTokens,
		},
	}
	if resp.Status != responses.ResponseStatusCompleted {
		return res, fmt.Errorf("status %s: %s", resp.Status, resp.IncompleteDetails.Reason)
	}
	return res, nil
}
