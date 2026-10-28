// Package httpapi exposes the API under /api/v1.
package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"mime"
	"net"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/fursa/fursa/services/api/internal/assess"
	"github.com/fursa/fursa/services/api/internal/auth"
	"github.com/fursa/fursa/services/api/internal/speech"
	"github.com/fursa/fursa/services/api/internal/workspace"
)

type Server struct {
	Pool           *pgxpool.Pool
	AllowedOrigins []string
	Auth           *auth.Service
	Workspace      *workspace.Service
	Limiter        *auth.RateLimiter
	// DevMailer, when set, exposes recent emails at /api/v1/dev/mail. Only
	// wired in development.
	DevMailer *auth.DevMailer
	// AI runs synchronous idea generation; assessments use the job worker.
	AI assess.Completer
	// Speech mints dictation tokens. Nil when no provider key is configured.
	Speech speech.Granter
	// SecureCookies uses the __Host- prefix and the Secure flag (production).
	SecureCookies bool
	// TrustedProxyHops is how many reverse proxies (e.g. the Next.js
	// rewrite) sit in front of the API, for reading the client IP.
	TrustedProxyHops int
}

const maxBodyBytes = 64 << 10

func (s *Server) Handler() http.Handler {
	if s.Limiter == nil {
		s.Limiter = auth.NewRateLimiter()
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.healthz)
	mux.HandleFunc("GET /api/v1/coverage", s.coverage)
	mux.HandleFunc("GET /api/v1/sources", s.listSources)
	mux.HandleFunc("GET /api/v1/attention", s.languageAttention)
	mux.HandleFunc("GET /api/v1/markets/{country}/context", s.marketContext)
	if s.Auth != nil && s.Workspace != nil {
		s.registerAuth(mux)
		s.registerWorkspace(mux)
		s.registerDictation(mux)
		s.registerTests(mux)
	}

	// CSRF: reject cross-origin state-changing browser requests using
	// Sec-Fetch-Site / Origin (OWASP's recommended primary defence).
	csrf := http.NewCrossOriginProtection()
	for _, o := range s.AllowedOrigins {
		if err := csrf.AddTrustedOrigin(o); err != nil {
			slog.Error("invalid trusted origin", "origin", o, "err", err)
		}
	}
	return withRequestID(s.withCORS(withRequestLog(csrf.Handler(requireJSONBody(mux)))))
}

// --- error envelope (docs/engineering/API_SPEC.md) ---

type apiError struct {
	Code       string         `json:"code"`
	MessageKey string         `json:"message_key"`
	RequestID  string         `json:"request_id,omitempty"`
	Details    map[string]any `json:"details,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("encode response", "err", err)
	}
}

func writeError(w http.ResponseWriter, status int, code, key string) {
	writeErrorDetails(w, status, code, key, nil)
}

func writeErrorDetails(w http.ResponseWriter, status int, code, key string, details map[string]any) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, status, map[string]apiError{"error": {Code: code, MessageKey: key, RequestID: w.Header().Get("X-Request-Id"), Details: details}})
}

func internalError(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("request failed", "path", r.URL.Path, "request_id", w.Header().Get("X-Request-Id"), "err", err)
	writeError(w, http.StatusInternalServerError, "INTERNAL", "errors.internal")
}

// fail maps service errors to HTTP responses; anything unknown is a 500 with
// no internal detail in the body.
func fail(w http.ResponseWriter, r *http.Request, err error) {
	var we *workspace.Error
	switch {
	case errors.As(err, &we):
		writeErrorDetails(w, we.Status, we.Code, "errors."+strings.ToLower(we.Code), we.Details)
	case errors.Is(err, auth.ErrInvalidCredentials):
		writeError(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "errors.invalid_credentials")
	case errors.Is(err, auth.ErrWeakPassword):
		writeErrorDetails(w, http.StatusUnprocessableEntity, "WEAK_PASSWORD", "errors.weak_password",
			map[string]any{"min": auth.MinPasswordLen, "max": auth.MaxPasswordLen})
	case errors.Is(err, auth.ErrInvalidEmail):
		writeError(w, http.StatusUnprocessableEntity, "INVALID_EMAIL", "errors.invalid_email")
	case errors.Is(err, auth.ErrInvalidToken):
		writeError(w, http.StatusBadRequest, "INVALID_TOKEN", "errors.invalid_token")
	case errors.Is(err, auth.ErrNoSession):
		writeError(w, http.StatusUnauthorized, "UNAUTHENTICATED", "errors.unauthenticated")
	default:
		internalError(w, r, err)
	}
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeError(w, http.StatusRequestEntityTooLarge, "TOO_LARGE", "errors.too_large")
		} else {
			writeError(w, http.StatusBadRequest, "MALFORMED", "errors.malformed")
		}
		return false
	}
	return true
}

func (s *Server) healthz(w http.ResponseWriter, r *http.Request) {
	if err := s.Pool.Ping(r.Context()); err != nil {
		writeError(w, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "errors.unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// --- middleware ---

// requireJSONBody rejects bodies that are not JSON. HTML forms cannot send
// application/json cross-site without a CORS preflight, so this backs up the
// CSRF check.
func requireJSONBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost || r.Method == http.MethodPatch || r.Method == http.MethodPut {
			if r.ContentLength != 0 {
				mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
				if mt != "application/json" {
					writeError(w, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", "errors.unsupported_media_type")
					return
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

// withCORS allows cross-origin requests only from configured origins. In the
// normal setup the browser calls the API through the Next.js same-origin
// proxy, so CORS is rarely exercised.
func (s *Server) withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if origin := r.Header.Get("Origin"); origin != "" && slices.Contains(s.AllowedOrigins, origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Idempotency-Key")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func withRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b := make([]byte, 8)
		_, _ = rand.Read(b)
		w.Header().Set("X-Request-Id", hex.EncodeToString(b))
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// Unwrap lets http.ResponseController reach the connection, so handlers
// behind this middleware can extend their write deadline.
func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

func withRequestLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		// Path only: query strings can carry tokens.
		slog.Info("http", "method", r.Method, "path", r.URL.Path, "status", rec.status, "ms", time.Since(start).Milliseconds(),
			"request_id", w.Header().Get("X-Request-Id"))
	})
}

// clientIP reads the address added by trusted proxies, falling back to the
// socket address. With hops=1, the last X-Forwarded-For entry is the client
// as seen by our own proxy; earlier entries are client-controlled.
func (s *Server) clientIP(r *http.Request) string {
	if s.TrustedProxyHops > 0 {
		parts := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
		if i := len(parts) - s.TrustedProxyHops; i >= 0 && i < len(parts) {
			if ip := strings.TrimSpace(parts[i]); ip != "" {
				return ip
			}
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (s *Server) rateLimited(w http.ResponseWriter, key string, limit int, span time.Duration) bool {
	if s.Limiter.Allow(key, limit, span) {
		return false
	}
	w.Header().Set("Retry-After", "60")
	writeError(w, http.StatusTooManyRequests, "RATE_LIMITED", "errors.rate_limited")
	return true
}

type ctxKey int

const principalKey ctxKey = 0

func principalFrom(ctx context.Context) *auth.Principal {
	p, _ := ctx.Value(principalKey).(*auth.Principal)
	return p
}
