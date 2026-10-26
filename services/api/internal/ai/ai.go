// Package ai is the provider adapter for bounded structured-output calls.
//
// Callers pass a model key from Models; the client never chooses a model,
// context length or service tier. Every call returns usage and cost so the
// caller can write it to the usage ledger, including for failed attempts.
package ai

import (
	"context"
	"fmt"
	"time"
)

type Provider string

const (
	Anthropic Provider = "anthropic"
	OpenAI    Provider = "openai"
)

// Model is a priced model configuration. Prices are USD per million tokens
// from the rate cards recorded in docs/engineering/AI_MODEL_SELECTION.md.
type Model struct {
	Key         string
	Provider    Provider
	APIModel    string
	InputPerM   float64
	CachedPerM  float64
	OutputPerM  float64
	RateCardRef string
}

// Models are the candidates under evaluation (rate cards read 2026-10-25).
var Models = map[string]Model{
	"claude-haiku-5-5":  {Key: "claude-haiku-5-5", Provider: Anthropic, APIModel: "claude-haiku-5-5", InputPerM: 0.10, CachedPerM: 0.01, OutputPerM: 0.50, RateCardRef: "anthropic-2026-10-06"},
	"claude-sonnet-5-5": {Key: "claude-sonnet-5-5", Provider: Anthropic, APIModel: "claude-sonnet-5-5", InputPerM: 2.00, CachedPerM: 0.20, OutputPerM: 10.00, RateCardRef: "anthropic-2026-10-06"},
	"claude-opus-5-5":   {Key: "claude-opus-5-5", Provider: Anthropic, APIModel: "claude-opus-5-5", InputPerM: 4.00, CachedPerM: 0.20, OutputPerM: 20.00, RateCardRef: "anthropic-2026-10-06"},
	"gpt-6-luna":        {Key: "gpt-6-luna", Provider: OpenAI, APIModel: "gpt-6-luna", InputPerM: 0.10, CachedPerM: 0.01, OutputPerM: 0.50, RateCardRef: "openai-2026-10-25"},
	"gpt-6.1-sol":       {Key: "gpt-6.1-sol", Provider: OpenAI, APIModel: "gpt-6.1-sol", InputPerM: 2.00, CachedPerM: 0.10, OutputPerM: 10.00, RateCardRef: "openai-2026-10-25"},
}

// Request is one bounded call that must return JSON matching Schema.
type Request struct {
	System     string
	User       string
	SchemaName string
	Schema     map[string]any
	Effort     string // low | medium | high
	MaxTokens  int64
}

type Usage struct {
	InputTokens     int64
	CachedTokens    int64
	OutputTokens    int64 // billed output, including reasoning
	ReasoningTokens int64 // subset of OutputTokens when the provider reports it
}

type Response struct {
	Text       string
	Usage      Usage
	CostUSD    float64
	Latency    time.Duration
	StopReason string
}

type Client struct {
	anthropic *anthropicClient
	openai    *openaiClient
}

// NewClient builds clients for the providers whose keys are non-empty.
func NewClient(anthropicKey, openaiKey string) *Client {
	c := &Client{}
	if anthropicKey != "" {
		c.anthropic = newAnthropic(anthropicKey)
	}
	if openaiKey != "" {
		c.openai = newOpenAI(openaiKey)
	}
	return c
}

func (c *Client) Complete(ctx context.Context, modelKey string, req Request) (Response, error) {
	m, ok := Models[modelKey]
	if !ok {
		return Response{}, fmt.Errorf("unknown model %q", modelKey)
	}
	start := time.Now()
	var res Response
	var err error
	switch m.Provider {
	case Anthropic:
		if c.anthropic == nil {
			return res, fmt.Errorf("no Anthropic key configured")
		}
		res, err = c.anthropic.complete(ctx, m, req)
	case OpenAI:
		if c.openai == nil {
			return res, fmt.Errorf("no OpenAI key configured")
		}
		res, err = c.openai.complete(ctx, m, req)
	}
	res.Latency = time.Since(start)
	res.CostUSD = m.Cost(res.Usage)
	return res, err
}

// Cost prices usage at standard rates. Cached tokens are billed at the cached
// rate and the rest of the input at the full rate.
func (m Model) Cost(u Usage) float64 {
	uncached := u.InputTokens - u.CachedTokens
	if uncached < 0 {
		uncached = 0
	}
	return (float64(uncached)*m.InputPerM + float64(u.CachedTokens)*m.CachedPerM + float64(u.OutputTokens)*m.OutputPerM) / 1e6
}
