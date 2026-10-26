package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/fursa/fursa/services/api/internal/auth"
	"github.com/fursa/fursa/services/api/internal/speech"
	"github.com/fursa/fursa/services/api/internal/workspace"
)

func (s *Server) registerDictation(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/dictation/sessions", s.ws(s.startDictation))
	mux.HandleFunc("POST /api/v1/dictation/sessions/{id}/finish", s.ws(s.finishDictation))
}

// startDictation reserves minutes, then returns a short-lived provider token
// the browser uses to stream audio straight to the provider. Audio and text
// never pass through or stay on FURSA's servers.
func (s *Server) startDictation(w http.ResponseWriter, r *http.Request, p *auth.Principal, a *workspace.Access) {
	if s.Speech == nil {
		writeError(w, http.StatusServiceUnavailable, "DICTATION_UNAVAILABLE", "errors.dictation_unavailable")
		return
	}
	if s.rateLimited(w, "dictation:"+p.UserID, 60, time.Hour) {
		return
	}
	var in struct {
		Language string `json:"language"`
	}
	if !decode(w, r, &in) {
		return
	}
	d, err := s.Workspace.StartDictation(r.Context(), a, in.Language)
	if err != nil {
		fail(w, r, err)
		return
	}
	tok, err := s.Speech.Grant(r.Context())
	if err != nil {
		slog.Error("dictation token", "request_id", w.Header().Get("X-Request-Id"), "err", err)
		// Return the reservation: nothing could have been streamed.
		if cerr := s.Workspace.CancelDictation(context.WithoutCancel(r.Context()), a, d.ID); cerr != nil {
			slog.Error("dictation cancel", "session", d.ID, "err", cerr)
		}
		writeError(w, http.StatusBadGateway, "DICTATION_FAILED", "errors.dictation_failed")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusCreated, map[string]any{
		"id":            d.ID,
		"token":         tok.AccessToken,
		"expires_in":    tok.ExpiresIn,
		"max_seconds":   d.MaxSeconds,
		"model":         speech.Model,
		"language_code": speech.LanguageCode(d.Language),
	})
}

func (s *Server) finishDictation(w http.ResponseWriter, r *http.Request, _ *auth.Principal, a *workspace.Access) {
	charged, err := s.Workspace.FinishDictation(r.Context(), a, r.PathValue("id"))
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"charged_seconds": charged})
}
