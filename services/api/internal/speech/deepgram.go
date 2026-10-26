// Package speech issues short-lived speech-to-text tokens. The API key stays
// on the server; the browser receives only a token valid for opening one
// streaming connection.
package speech

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Model and language codes sent to the browser, so the server decides which
// provider model runs. ar-LB is Nova-3's Lebanese Arabic (pilot market).
const Model = "nova-3"

var languageCodes = map[string]string{"en": "en", "ar": "ar-LB"}

// LanguageCode maps a FURSA locale to the provider's language code.
func LanguageCode(locale string) string { return languageCodes[locale] }

// Granter mints a temporary streaming token.
type Granter interface {
	Grant(ctx context.Context) (Token, error)
}

type Token struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
}

// Deepgram calls POST /v1/auth/grant. The key needs Member permissions.
type Deepgram struct {
	Key     string
	BaseURL string
	HTTP    *http.Client
}

func NewDeepgram(key string) *Deepgram {
	return &Deepgram{Key: key, BaseURL: "https://api.deepgram.com", HTTP: &http.Client{Timeout: 10 * time.Second}}
}

// tokenTTL only needs to cover opening the WebSocket; the connection stays
// open after the token expires.
const tokenTTL = 30

func (d *Deepgram) Grant(ctx context.Context) (Token, error) {
	body, _ := json.Marshal(map[string]int{"ttl_seconds": tokenTTL})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.BaseURL+"/v1/auth/grant", bytes.NewReader(body))
	if err != nil {
		return Token{}, err
	}
	req.Header.Set("Authorization", "Token "+d.Key)
	req.Header.Set("Content-Type", "application/json")
	res, err := d.HTTP.Do(req)
	if err != nil {
		return Token{}, fmt.Errorf("deepgram grant: %w", err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	if res.StatusCode != http.StatusOK {
		// The body is Deepgram's error message; it never contains our key.
		return Token{}, fmt.Errorf("deepgram grant: status %d: %s", res.StatusCode, bytes.TrimSpace(raw))
	}
	var t Token
	if err := json.Unmarshal(raw, &t); err != nil || t.AccessToken == "" {
		return Token{}, fmt.Errorf("deepgram grant: unexpected response")
	}
	return t, nil
}
