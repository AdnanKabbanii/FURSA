package httpapi

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/fursa/fursa/services/api/internal/auth"
)

func (s *Server) cookieName() string {
	if s.SecureCookies {
		return "__Host-fursa_session"
	}
	return "fursa_session"
}

func (s *Server) setSessionCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name: s.cookieName(), Value: token, Path: "/", HttpOnly: true, Secure: s.SecureCookies,
		SameSite: http.SameSiteLaxMode, MaxAge: int(auth.AbsoluteTimeout.Seconds()),
	})
}

func (s *Server) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: s.cookieName(), Value: "", Path: "/", HttpOnly: true, Secure: s.SecureCookies,
		SameSite: http.SameSiteLaxMode, MaxAge: -1})
}

func (s *Server) sessionToken(r *http.Request) string {
	c, err := r.Cookie(s.cookieName())
	if err != nil {
		return ""
	}
	return c.Value
}

// authed requires a valid session and puts the principal in the context.
func (s *Server) authed(h func(http.ResponseWriter, *http.Request, *auth.Principal)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		p, err := s.Auth.Authenticate(r.Context(), s.sessionToken(r))
		if err != nil {
			s.clearSessionCookie(w)
			fail(w, r, err)
			return
		}
		h(w, r.WithContext(context.WithValue(r.Context(), principalKey, p)), p)
	}
}

func (s *Server) registerAuth(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/auth/signup", s.signup)
	mux.HandleFunc("POST /api/v1/auth/login", s.login)
	mux.HandleFunc("POST /api/v1/auth/logout", s.logout)
	mux.HandleFunc("POST /api/v1/auth/verify-email", s.verifyEmail)
	mux.HandleFunc("POST /api/v1/auth/password/forgot", s.forgotPassword)
	mux.HandleFunc("POST /api/v1/auth/password/reset", s.resetPassword)
	mux.HandleFunc("POST /api/v1/auth/resend-verification", s.authed(s.resendVerification))
	mux.HandleFunc("POST /api/v1/auth/password/change", s.authed(s.changePassword))
	mux.HandleFunc("GET /api/v1/auth/sessions", s.authed(s.listSessions))
	mux.HandleFunc("DELETE /api/v1/auth/sessions/{id}", s.authed(s.revokeSession))
	mux.HandleFunc("POST /api/v1/auth/sessions/revoke-others", s.authed(s.revokeOtherSessions))
	if s.DevMailer != nil {
		mux.HandleFunc("GET /api/v1/dev/mail", func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, http.StatusOK, map[string]any{"messages": s.DevMailer.Recent(strings.ToLower(r.URL.Query().Get("to")))})
		})
	}
}

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Locale   string `json:"locale"`
}

// signup returns the same 202 shape whether or not the email was new. For a
// new account the session cookie is set and authenticated is true.
func (s *Server) signup(w http.ResponseWriter, r *http.Request) {
	ip := s.clientIP(r)
	if s.rateLimited(w, "signup:"+ip, 5, time.Hour) {
		return
	}
	var in credentials
	if !decode(w, r, &in) {
		return
	}
	res, err := s.Auth.Signup(r.Context(), in.Email, in.Password, in.Locale, r.UserAgent(), ip)
	if err != nil {
		fail(w, r, err)
		return
	}
	if res.Created {
		s.setSessionCookie(w, res.Token)
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"authenticated": res.Created, "verification_required": true})
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	ip := s.clientIP(r)
	var in credentials
	if !decode(w, r, &in) {
		return
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if s.rateLimited(w, "login-ip:"+ip, 50, 15*time.Minute) || s.rateLimited(w, "login:"+ip+":"+email, 10, 15*time.Minute) {
		return
	}
	token, err := s.Auth.Login(r.Context(), in.Email, in.Password, r.UserAgent(), ip)
	if err != nil {
		fail(w, r, err)
		return
	}
	s.setSessionCookie(w, token)
	writeJSON(w, http.StatusOK, map[string]any{"authenticated": true})
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if token := s.sessionToken(r); token != "" {
		if err := s.Auth.Logout(r.Context(), token); err != nil {
			internalError(w, r, err)
			return
		}
	}
	s.clearSessionCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

type tokenBody struct {
	Token    string `json:"token"`
	Password string `json:"password"`
}

func (s *Server) verifyEmail(w http.ResponseWriter, r *http.Request) {
	if s.rateLimited(w, "token:"+s.clientIP(r), 20, time.Hour) {
		return
	}
	var in tokenBody
	if !decode(w, r, &in) {
		return
	}
	if err := s.Auth.VerifyEmail(r.Context(), in.Token); err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"verified": true})
}

func (s *Server) resendVerification(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	if s.rateLimited(w, "resend:"+p.UserID, 3, time.Hour) {
		return
	}
	if err := s.Auth.ResendVerification(r.Context(), p); err != nil {
		fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusAccepted)
}

func (s *Server) forgotPassword(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if !decode(w, r, &in) {
		return
	}
	ip := s.clientIP(r)
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if s.rateLimited(w, "forgot-ip:"+ip, 10, time.Hour) || s.rateLimited(w, "forgot:"+email, 3, time.Hour) {
		return
	}
	if err := s.Auth.RequestPasswordReset(r.Context(), in.Email, ip); err != nil {
		internalError(w, r, err)
		return
	}
	// Same response whether or not the account exists.
	w.WriteHeader(http.StatusAccepted)
}

func (s *Server) resetPassword(w http.ResponseWriter, r *http.Request) {
	ip := s.clientIP(r)
	if s.rateLimited(w, "token:"+ip, 20, time.Hour) {
		return
	}
	var in tokenBody
	if !decode(w, r, &in) {
		return
	}
	token, err := s.Auth.ResetPassword(r.Context(), in.Token, in.Password, r.UserAgent(), ip)
	if err != nil {
		fail(w, r, err)
		return
	}
	s.setSessionCookie(w, token)
	writeJSON(w, http.StatusOK, map[string]any{"authenticated": true})
}

func (s *Server) changePassword(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	if s.rateLimited(w, "change-pw:"+p.UserID, 10, time.Hour) {
		return
	}
	var in struct {
		Current string `json:"current_password"`
		New     string `json:"new_password"`
	}
	if !decode(w, r, &in) {
		return
	}
	if err := s.Auth.ChangePassword(r.Context(), p, in.Current, in.New, s.clientIP(r)); err != nil {
		fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) listSessions(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	list, err := s.Auth.ListSessions(r.Context(), p)
	if err != nil {
		internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"sessions": list})
}

func (s *Server) revokeSession(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	id := r.PathValue("id")
	if !isUUID(id) {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "errors.not_found")
		return
	}
	ok, err := s.Auth.RevokeSession(r.Context(), p, id)
	if err != nil {
		internalError(w, r, err)
		return
	}
	if !ok {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "errors.not_found")
		return
	}
	if id == p.SessionID {
		s.clearSessionCookie(w)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) revokeOtherSessions(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	if err := s.Auth.RevokeOtherSessions(r.Context(), p); err != nil {
		internalError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func isUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, c := range s {
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		default:
			if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
				return false
			}
		}
	}
	return true
}
