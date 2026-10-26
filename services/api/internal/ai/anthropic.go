package ai

import (
	"context"
	"fmt"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

type anthropicClient struct {
	c anthropic.Client
}

func newAnthropic(key string) *anthropicClient {
	return &anthropicClient{c: anthropic.NewClient(option.WithAPIKey(key), option.WithMaxRetries(2))}
}

func (a *anthropicClient) complete(ctx context.Context, m Model, req Request) (Response, error) {
	// Thinking stays at the model default (adaptive); depth is set by effort.
	stream := a.c.Messages.NewStreaming(ctx, anthropic.MessageNewParams{
		Model:     anthropic.Model(m.APIModel),
		MaxTokens: req.MaxTokens,
		System:    []anthropic.TextBlockParam{{Text: req.System}},
		Messages:  []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(req.User))},
		OutputConfig: anthropic.OutputConfigParam{
			Effort: anthropic.OutputConfigEffort(req.Effort),
			Format: anthropic.JSONOutputFormatParam{Schema: req.Schema},
		},
	})
	var msg anthropic.Message
	for stream.Next() {
		if err := msg.Accumulate(stream.Current()); err != nil {
			return Response{}, fmt.Errorf("accumulate stream: %w", err)
		}
	}
	res := Response{
		StopReason: string(msg.StopReason),
		Usage: Usage{
			// Anthropic reports cache reads separately from input_tokens.
			InputTokens:  msg.Usage.InputTokens + msg.Usage.CacheReadInputTokens + msg.Usage.CacheCreationInputTokens,
			CachedTokens: msg.Usage.CacheReadInputTokens,
			OutputTokens: msg.Usage.OutputTokens,
		},
	}
	if err := stream.Err(); err != nil {
		return res, err
	}
	var b strings.Builder
	for _, block := range msg.Content {
		if t, ok := block.AsAny().(anthropic.TextBlock); ok {
			b.WriteString(t.Text)
		}
	}
	res.Text = b.String()
	if msg.StopReason == anthropic.StopReasonRefusal {
		return res, fmt.Errorf("refusal: %s", msg.StopDetails.Category)
	}
	if msg.StopReason == anthropic.StopReasonMaxTokens {
		return res, fmt.Errorf("hit max_tokens")
	}
	return res, nil
}
