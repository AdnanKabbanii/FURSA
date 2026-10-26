// Package sources holds connectors for external public data providers.
//
// A connector only fetches and normalises. Whether a source may be collected,
// displayed or sent to a model is decided by its source_permissions row, which
// the ingest package checks before calling Fetch.
package sources

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync/atomic"
	"time"
)

type Market struct {
	CountryCode string
	ISO3        string
	FIPS        string
}

type Indicator struct {
	ID           string
	SourceID     string
	ExternalCode string
	LabelEN      string
	LabelAR      string
	Unit         string
	Category     string
	SignalClass  string
	CaveatEN     string
	CaveatAR     string
	// MaxAgeYears is how many calendar years old the latest figure may be and
	// still reach idea generation. Zero means the default for volatile figures
	// (assess.DefaultMaxAgeYears); slow-moving structural series allow more.
	MaxAgeYears int
	// License and Upstream are filled by connectors that read per-series
	// metadata during Fetch; empty means the provider did not state them.
	License  string
	Upstream string
}

// Observation keeps Value as decimal text so provider precision survives into
// the numeric column. A nil Value means the provider listed the period without
// a value.
type Observation struct {
	IndicatorID     string
	CountryCode     string
	Period          string
	Value           *string
	IsProjection    bool
	ProviderStatus  string
	SourceURL       string
	ProviderUpdated *time.Time
}

type POICount struct {
	CountryCode string
	Category    string
	OSMFilter   string
	Count       int
	SnapshotAt  time.Time
}

type Result struct {
	// Indicators overrides Connector.Indicators() when a connector enriches
	// or filters indicators during Fetch.
	Indicators   []Indicator
	Observations []Observation
	POICounts    []POICount
	// Attention holds language-wide (not country) topic views.
	Attention []AttentionPoint
}

type Connector interface {
	SourceID() string
	Indicators() []Indicator
	Fetch(ctx context.Context, c *Client, markets []Market) (Result, error)
}

// All returns every implemented connector. Implemented is not the same as
// enabled: see source_permissions.status.
func All() []Connector {
	return []Connector{WorldBank{}, IMFWEO{}, ILOSTAT{}, OSMOverpass{}, UNESCOUIS{}, GDELT{}, WikimediaPageviews{}}
}

// Client is a small HTTP client with a fixed user agent, bounded retries and a
// request counter for the ingest audit record.
type Client struct {
	HTTP      *http.Client
	UserAgent string
	requests  atomic.Int64
}

func NewClient(userAgent string) *Client {
	return &Client{HTTP: &http.Client{Timeout: 3 * time.Minute}, UserAgent: userAgent}
}

func (c *Client) Requests() int { return int(c.requests.Load()) }

var errRetryable = errors.New("retryable")

// Do sends req (rebuilt by newReq on each attempt so bodies can be replayed)
// and returns the body of a 200 response. 429 and 5xx are retried up to three
// times with backoff, honouring Retry-After when it is given in seconds.
func (c *Client) Do(ctx context.Context, newReq func(ctx context.Context) (*http.Request, error)) ([]byte, error) {
	backoff := 2 * time.Second
	var lastErr error
	for attempt := 0; attempt < 4; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff):
			}
			backoff *= 2
		}
		req, err := newReq(ctx)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", c.UserAgent)
		c.requests.Add(1)
		resp, err := c.HTTP.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
		resp.Body.Close()
		switch {
		case resp.StatusCode == http.StatusOK && readErr == nil:
			return body, nil
		case resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500:
			if s, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && s > 0 && s <= 120 {
				backoff = time.Duration(s) * time.Second
			}
			lastErr = fmt.Errorf("%w: %s returned %d", errRetryable, req.URL.Host, resp.StatusCode)
		case readErr != nil:
			lastErr = readErr
		default:
			return nil, fmt.Errorf("%s returned %d: %.200s", req.URL.Host, resp.StatusCode, body)
		}
	}
	return nil, lastErr
}

func (c *Client) GetJSON(ctx context.Context, url string, out any) error {
	body, err := c.Do(ctx, func(ctx context.Context) (*http.Request, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err == nil {
			req.Header.Set("Accept", "application/json")
		}
		return req, err
	})
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("decode %s: %w", url, err)
	}
	return nil
}

func strPtr(s string) *string { return &s }
