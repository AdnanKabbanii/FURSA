package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/fursa/fursa/services/api/internal/assess"
	"github.com/fursa/fursa/services/api/internal/auth"
	"github.com/fursa/fursa/services/api/internal/workspace"
)

// ws requires a session and a current membership of the active workspace.
// Path ids are checked for UUID shape so malformed ids are plain 404s.
func (s *Server) ws(h func(http.ResponseWriter, *http.Request, *auth.Principal, *workspace.Access)) http.HandlerFunc {
	return s.authed(func(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
		for _, name := range []string{"id", "child"} {
			if v := r.PathValue(name); v != "" && !isUUID(v) {
				writeError(w, http.StatusNotFound, "NOT_FOUND", "errors.not_found")
				return
			}
		}
		a, err := s.Workspace.Resolve(r.Context(), s.Auth, p)
		if err != nil {
			fail(w, r, err)
			return
		}
		h(w, r, p, a)
	})
}

func (s *Server) registerWorkspace(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/plans", s.listPlans)
	mux.HandleFunc("GET /api/v1/me", s.ws(s.me))
	mux.HandleFunc("PATCH /api/v1/me", s.ws(s.updateMe))
	mux.HandleFunc("POST /api/v1/me/workspace", s.ws(s.switchWorkspace))

	mux.HandleFunc("GET /api/v1/projects", s.ws(s.listProjects))
	mux.HandleFunc("POST /api/v1/projects", s.ws(s.createProject))
	mux.HandleFunc("GET /api/v1/projects/{id}", s.ws(s.getProject))
	mux.HandleFunc("PATCH /api/v1/projects/{id}", s.ws(s.updateProject))
	mux.HandleFunc("POST /api/v1/projects/{id}/archive", s.ws(s.archiveProject))
	mux.HandleFunc("POST /api/v1/projects/{id}/resume", s.ws(s.resumeProject))

	mux.HandleFunc("GET /api/v1/projects/{id}/evidence", s.ws(list(s.Workspace.ListEvidence, "evidence")))
	mux.HandleFunc("POST /api/v1/projects/{id}/evidence", s.ws(create(s.Workspace.AddEvidence)))
	mux.HandleFunc("DELETE /api/v1/projects/{id}/evidence/{child}", s.ws(s.deleteEvidence))
	mux.HandleFunc("GET /api/v1/projects/{id}/assumptions", s.ws(list(s.Workspace.ListAssumptions, "assumptions")))
	mux.HandleFunc("POST /api/v1/projects/{id}/assumptions", s.ws(create(s.Workspace.AddAssumption)))
	mux.HandleFunc("PATCH /api/v1/projects/{id}/assumptions/{child}", s.ws(update(s.Workspace.UpdateAssumption)))
	mux.HandleFunc("GET /api/v1/projects/{id}/experiments", s.ws(list(s.Workspace.ListExperiments, "experiments")))
	mux.HandleFunc("POST /api/v1/projects/{id}/experiments", s.ws(create(s.Workspace.AddExperiment)))
	mux.HandleFunc("PATCH /api/v1/projects/{id}/experiments/{child}", s.ws(update(s.Workspace.UpdateExperiment)))
	mux.HandleFunc("GET /api/v1/projects/{id}/decisions", s.ws(list(s.Workspace.ListDecisions, "decisions")))
	mux.HandleFunc("POST /api/v1/projects/{id}/decisions", s.ws(create(s.Workspace.AddDecision)))

	mux.HandleFunc("GET /api/v1/projects/{id}/assessments", s.ws(list(s.Workspace.ListAssessments, "assessments")))
	mux.HandleFunc("POST /api/v1/projects/{id}/assessments", s.ws(s.requestAssessment))
	mux.HandleFunc("GET /api/v1/assessments/{id}", s.ws(s.getAssessment))
	mux.HandleFunc("GET /api/v1/jobs/{id}", s.ws(s.getJob))
	mux.HandleFunc("POST /api/v1/jobs/{id}/cancel", s.ws(s.cancelJob))

	mux.HandleFunc("GET /api/v1/dashboard", s.ws(s.dashboard))
	mux.HandleFunc("GET /api/v1/profile", s.ws(s.getProfile))
	mux.HandleFunc("PUT /api/v1/profile", s.ws(s.saveProfile))
	mux.HandleFunc("GET /api/v1/idea-starters", s.ws(s.listIdeaBatches))
	mux.HandleFunc("POST /api/v1/idea-starters", s.ws(s.generateIdeas))
	mux.HandleFunc("GET /api/v1/idea-starters/{id}", s.ws(s.getIdeaBatch))
	mux.HandleFunc("POST /api/v1/idea-starters/{id}/adopt", s.ws(s.adoptStarter))

	mux.HandleFunc("GET /api/v1/workspace/members", s.ws(s.listMembers))
	mux.HandleFunc("POST /api/v1/workspace/invites", s.ws(s.createInvite))
	mux.HandleFunc("DELETE /api/v1/workspace/invites/{id}", s.ws(s.revokeInvite))
	mux.HandleFunc("DELETE /api/v1/workspace/members/{id}", s.ws(s.removeMember))
	mux.HandleFunc("POST /api/v1/invites/accept", s.authed(s.acceptInvite))
}

// --- generic child-resource handlers ---

func list[T any](fn func(ctx context.Context, a *workspace.Access, projectID string) ([]T, error), key string) func(http.ResponseWriter, *http.Request, *auth.Principal, *workspace.Access) {
	return func(w http.ResponseWriter, r *http.Request, _ *auth.Principal, a *workspace.Access) {
		items, err := fn(r.Context(), a, r.PathValue("id"))
		if err != nil {
			fail(w, r, err)
			return
		}
		if items == nil {
			items = []T{}
		}
		writeJSON(w, http.StatusOK, map[string]any{key: items})
	}
}

func create[In, Out any](fn func(ctx context.Context, a *workspace.Access, projectID string, in In) (Out, error)) func(http.ResponseWriter, *http.Request, *auth.Principal, *workspace.Access) {
	return func(w http.ResponseWriter, r *http.Request, _ *auth.Principal, a *workspace.Access) {
		var in In
		if !decode(w, r, &in) {
			return
		}
		out, err := fn(r.Context(), a, r.PathValue("id"), in)
		if err != nil {
			fail(w, r, err)
			return
		}
		writeJSON(w, http.StatusCreated, out)
	}
}

func update[In, Out any](fn func(ctx context.Context, a *workspace.Access, projectID, id string, in In) (Out, error)) func(http.ResponseWriter, *http.Request, *auth.Principal, *workspace.Access) {
	return func(w http.ResponseWriter, r *http.Request, _ *auth.Principal, a *workspace.Access) {
		var in In
		if !decode(w, r, &in) {
			return
		}
		out, err := fn(r.Context(), a, r.PathValue("id"), r.PathValue("child"), in)
		if err != nil {
			fail(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	}
}

// --- account ---

func (s *Server) listPlans(w http.ResponseWriter, r *http.Request) {
	plans, err := s.Workspace.Plans(r.Context())
	if err != nil {
		internalError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=300")
	writeJSON(w, http.StatusOK, map[string]any{"plans": plans, "payments_enabled": false})
}

func (s *Server) me(w http.ResponseWriter, r *http.Request, p *auth.Principal, a *workspace.Access) {
	usage, err := s.Workspace.Usage(r.Context(), a)
	if err != nil {
		internalError(w, r, err)
		return
	}
	memberships, err := s.Workspace.Memberships(r.Context(), p.UserID)
	if err != nil {
		internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"user":        map[string]any{"id": p.UserID, "email": p.Email, "email_verified": p.EmailVerified, "locale": p.Locale},
		"workspace":   map[string]any{"id": a.WorkspaceID, "role": a.Role},
		"plan":        a.Plan,
		"usage":       usage,
		"memberships": memberships,
	})
}

func (s *Server) updateMe(w http.ResponseWriter, r *http.Request, p *auth.Principal, _ *workspace.Access) {
	var in struct {
		Locale string `json:"locale"`
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Locale != "ar" && in.Locale != "en" {
		writeErrorDetails(w, http.StatusUnprocessableEntity, "INVALID_INPUT", "errors.invalid_input", map[string]any{"field": "locale"})
		return
	}
	if _, err := s.Pool.Exec(r.Context(), `update users set locale = $2 where id = $1`, p.UserID, in.Locale); err != nil {
		internalError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) switchWorkspace(w http.ResponseWriter, r *http.Request, p *auth.Principal, _ *workspace.Access) {
	var in struct {
		WorkspaceID string `json:"workspace_id"`
	}
	if !decode(w, r, &in) {
		return
	}
	if !isUUID(in.WorkspaceID) || s.Auth.SetActiveWorkspace(r.Context(), p, in.WorkspaceID) != nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "errors.not_found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- projects ---

func (s *Server) listProjects(w http.ResponseWriter, r *http.Request, _ *auth.Principal, a *workspace.Access) {
	projects, err := s.Workspace.ListProjects(r.Context(), a)
	if err != nil {
		fail(w, r, err)
		return
	}
	if projects == nil {
		projects = []workspace.Project{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"projects": projects})
}

func (s *Server) createProject(w http.ResponseWriter, r *http.Request, _ *auth.Principal, a *workspace.Access) {
	var in workspace.ProjectInput
	if !decode(w, r, &in) {
		return
	}
	p, err := s.Workspace.CreateProject(r.Context(), a, in)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

func (s *Server) getProject(w http.ResponseWriter, r *http.Request, _ *auth.Principal, a *workspace.Access) {
	p, err := s.Workspace.GetProject(r.Context(), a, r.PathValue("id"))
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) updateProject(w http.ResponseWriter, r *http.Request, _ *auth.Principal, a *workspace.Access) {
	var in workspace.ProjectInput
	if !decode(w, r, &in) {
		return
	}
	p, err := s.Workspace.UpdateProject(r.Context(), a, r.PathValue("id"), in)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) archiveProject(w http.ResponseWriter, r *http.Request, _ *auth.Principal, a *workspace.Access) {
	p, err := s.Workspace.ArchiveProject(r.Context(), a, r.PathValue("id"))
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) resumeProject(w http.ResponseWriter, r *http.Request, _ *auth.Principal, a *workspace.Access) {
	p, err := s.Workspace.ResumeProject(r.Context(), a, r.PathValue("id"))
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) deleteEvidence(w http.ResponseWriter, r *http.Request, _ *auth.Principal, a *workspace.Access) {
	if err := s.Workspace.DeleteEvidence(r.Context(), a, r.PathValue("id"), r.PathValue("child")); err != nil {
		fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- assessments ---

func (s *Server) requestAssessment(w http.ResponseWriter, r *http.Request, _ *auth.Principal, a *workspace.Access) {
	if s.rateLimited(w, "assess:"+a.WorkspaceID, 10, time.Hour) {
		return
	}
	job, created, err := s.Workspace.RequestAssessment(r.Context(), a, r.PathValue("id"), r.Header.Get("Idempotency-Key"))
	if err != nil {
		fail(w, r, err)
		return
	}
	status := http.StatusAccepted
	if !created {
		status = http.StatusOK
	}
	writeJSON(w, status, map[string]any{"job": job, "status_url": "/api/v1/jobs/" + job.ID})
}

func (s *Server) getJob(w http.ResponseWriter, r *http.Request, _ *auth.Principal, a *workspace.Access) {
	j, err := s.Workspace.GetJob(r.Context(), a, r.PathValue("id"))
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, j)
}

func (s *Server) cancelJob(w http.ResponseWriter, r *http.Request, _ *auth.Principal, a *workspace.Access) {
	j, err := s.Workspace.CancelJob(r.Context(), a, r.PathValue("id"))
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, j)
}

func (s *Server) getAssessment(w http.ResponseWriter, r *http.Request, _ *auth.Principal, a *workspace.Access) {
	x, err := s.Workspace.GetAssessment(r.Context(), a, r.PathValue("id"))
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, x)
}

// --- members ---

func (s *Server) listMembers(w http.ResponseWriter, r *http.Request, _ *auth.Principal, a *workspace.Access) {
	members, invites, err := s.Workspace.Members(r.Context(), a)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"members": members, "invites": invites, "seats": a.Plan.Seats})
}

func (s *Server) createInvite(w http.ResponseWriter, r *http.Request, _ *auth.Principal, a *workspace.Access) {
	if s.rateLimited(w, "invite:"+a.WorkspaceID, 20, 24*time.Hour) {
		return
	}
	var in struct {
		Email string `json:"email"`
	}
	if !decode(w, r, &in) {
		return
	}
	inv, err := s.Workspace.CreateInvite(r.Context(), a, in.Email)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, inv)
}

func (s *Server) revokeInvite(w http.ResponseWriter, r *http.Request, _ *auth.Principal, a *workspace.Access) {
	if err := s.Workspace.RevokeInvite(r.Context(), a, r.PathValue("id")); err != nil {
		fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) removeMember(w http.ResponseWriter, r *http.Request, _ *auth.Principal, a *workspace.Access) {
	if err := s.Workspace.RemoveMember(r.Context(), a, r.PathValue("id")); err != nil {
		fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) acceptInvite(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	if s.rateLimited(w, "accept:"+p.UserID, 20, time.Hour) {
		return
	}
	var in tokenBody
	if !decode(w, r, &in) {
		return
	}
	workspaceID, err := s.Workspace.AcceptInvite(r.Context(), p, in.Token)
	if err != nil {
		fail(w, r, err)
		return
	}
	if err := s.Auth.SetActiveWorkspace(r.Context(), p, workspaceID); err != nil {
		internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"workspace_id": workspaceID})
}

// --- idea starters ---

func (s *Server) getProfile(w http.ResponseWriter, r *http.Request, p *auth.Principal, _ *workspace.Access) {
	prof, err := s.Workspace.GetProfile(r.Context(), p.UserID)
	if err != nil {
		internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"profile": prof})
}

func (s *Server) saveProfile(w http.ResponseWriter, r *http.Request, p *auth.Principal, _ *workspace.Access) {
	var in assess.Profile
	if !decode(w, r, &in) {
		return
	}
	prof, err := s.Workspace.SaveProfile(r.Context(), p.UserID, in)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"profile": prof})
}

func (s *Server) listIdeaBatches(w http.ResponseWriter, r *http.Request, _ *auth.Principal, a *workspace.Access) {
	batches, err := s.Workspace.ListIdeaBatches(r.Context(), a)
	if err != nil {
		internalError(w, r, err)
		return
	}
	if batches == nil {
		batches = []workspace.IdeaBatch{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"batches": batches})
}

// generateIdeas starts a batch and returns it at once (202); the pipeline
// runs in the background and clients follow it with getIdeaBatch.
func (s *Server) generateIdeas(w http.ResponseWriter, r *http.Request, p *auth.Principal, a *workspace.Access) {
	if s.AI == nil {
		writeError(w, http.StatusServiceUnavailable, "AI_UNAVAILABLE", "errors.unavailable")
		return
	}
	if s.rateLimited(w, "ideas:"+p.UserID, 10, time.Hour) {
		return
	}
	batch, err := s.Workspace.GenerateIdeas(r.Context(), a, s.AI, r.Header.Get("Idempotency-Key"))
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusAccepted, batch)
}

func (s *Server) getIdeaBatch(w http.ResponseWriter, r *http.Request, _ *auth.Principal, a *workspace.Access) {
	batch, err := s.Workspace.GetIdeaBatch(r.Context(), a, r.PathValue("id"))
	if err != nil {
		fail(w, r, err)
		return
	}
	// Progress changes every few seconds; never let a cache serve it stale.
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, batch)
}

func (s *Server) adoptStarter(w http.ResponseWriter, r *http.Request, _ *auth.Principal, a *workspace.Access) {
	var in struct {
		Index  int    `json:"index"`
		Locale string `json:"locale"`
	}
	if !decode(w, r, &in) {
		return
	}
	project, err := s.Workspace.AdoptStarter(r.Context(), a, r.PathValue("id"), in.Index, in.Locale)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, project)
}

func (s *Server) dashboard(w http.ResponseWriter, r *http.Request, _ *auth.Principal, a *workspace.Access) {
	d, err := s.Workspace.Dashboard(r.Context(), a)
	if err != nil {
		internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}
