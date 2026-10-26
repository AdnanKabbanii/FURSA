// Package config reads process configuration from the environment.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Env         string // development | staging | production
	DatabaseURL string
	// EmbeddedPostgres starts a throwaway local Postgres for development when
	// Docker or a native install is unavailable. Refused outside development.
	EmbeddedPostgres bool
	EmbeddedDataDir  string
	HTTPAddr         string
	// AllowedOrigins lists browser origins permitted to call the API.
	AllowedOrigins []string
	UserAgent      string
	// AppURL is the public web origin used in email links.
	AppURL string
	// SecureCookies sets Secure and the __Host- prefix. On unless development.
	SecureCookies bool
	// TrustedProxyHops is the number of reverse proxies in front of the API
	// (1 when the Next.js app proxies /api/v1).
	TrustedProxyHops int
	// RunWorker runs the assessment worker inside `serve`.
	RunWorker bool
	// Model provider keys. Server-side only; never sent to the browser.
	OpenAIKey    string
	AnthropicKey string
	// DeepgramKey mints short-lived dictation tokens; dictation is off without it.
	DeepgramKey string
}

func Load() (Config, error) {
	c := Config{
		Env:              getenv("FURSA_ENV", "development"),
		DatabaseURL:      os.Getenv("DATABASE_URL"),
		EmbeddedPostgres: os.Getenv("FURSA_EMBEDDED_PG") == "1",
		EmbeddedDataDir:  getenv("FURSA_EMBEDDED_PG_DIR", ".data/pg"),
		HTTPAddr:         getenv("FURSA_HTTP_ADDR", ":8080"),
		AllowedOrigins:   splitList(getenv("FURSA_ALLOWED_ORIGINS", "http://localhost:3000")),
		UserAgent:        getenv("FURSA_USER_AGENT", "FURSA-research/0.1 (+https://github.com/fursa)"),
		AppURL:           getenv("FURSA_APP_URL", "http://localhost:3000"),
		TrustedProxyHops: atoi(os.Getenv("FURSA_TRUSTED_PROXY_HOPS")),
		OpenAIKey:        os.Getenv("OPENAI_API_KEY"),
		AnthropicKey:     os.Getenv("ANTHROPIC_API_KEY"),
		DeepgramKey:      os.Getenv("DEEPGRAM_API_KEY"),
	}
	c.SecureCookies = c.Env != "development"
	c.RunWorker = os.Getenv("FURSA_WORKER") == "1" || (c.Env == "development" && os.Getenv("FURSA_WORKER") != "0")
	if c.EmbeddedPostgres && c.Env != "development" {
		return c, fmt.Errorf("FURSA_EMBEDDED_PG is only allowed when FURSA_ENV=development")
	}
	if c.DatabaseURL == "" && !c.EmbeddedPostgres {
		return c, fmt.Errorf("set DATABASE_URL, or FURSA_EMBEDDED_PG=1 for local development")
	}
	return c, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func atoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 {
		return 0
	}
	return n
}

func splitList(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}
