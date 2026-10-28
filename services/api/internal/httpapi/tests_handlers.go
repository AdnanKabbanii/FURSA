package httpapi

import (
	"net/http"
	"strconv"

	"github.com/fursa/fursa/services/api/internal/auth"
	"github.com/fursa/fursa/services/api/internal/workspace"
)

// The two-week test loop. A test is an experiment; every route checks that it
// belongs to the caller's workspace.
func (s *Server) registerTests(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/today", s.ws(s.today))
	mux.HandleFunc("POST /api/v1/projects/{id}/tests", s.ws(create(s.Workspace.StartTest)))
	mux.HandleFunc("GET /api/v1/tests/{id}", s.ws(s.getTest))
	mux.HandleFunc("POST /api/v1/tests/{id}/contacts", s.ws(create(s.Workspace.AddContact)))
	mux.HandleFunc("PATCH /api/v1/tests/{id}/contacts/{child}", s.ws(update(s.Workspace.UpdateContact)))
	mux.HandleFunc("DELETE /api/v1/tests/{id}/contacts/{child}", s.ws(s.deleteContact))
	mux.HandleFunc("PUT /api/v1/tests/{id}/steps/{index}", s.ws(s.setStep))
	mux.HandleFunc("POST /api/v1/tests/{id}/notes", s.ws(create(s.Workspace.AddTestNote)))
	mux.HandleFunc("POST /api/v1/tests/{id}/decide", s.ws(create(s.Workspace.DecideTest)))
}

func (s *Server) today(w http.ResponseWriter, r *http.Request, _ *auth.Principal, a *workspace.Access) {
	t, err := s.Workspace.Today(r.Context(), a)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (s *Server) getTest(w http.ResponseWriter, r *http.Request, _ *auth.Principal, a *workspace.Access) {
	v, err := s.Workspace.GetTest(r.Context(), a, r.PathValue("id"))
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) deleteContact(w http.ResponseWriter, r *http.Request, _ *auth.Principal, a *workspace.Access) {
	if err := s.Workspace.DeleteContact(r.Context(), a, r.PathValue("id"), r.PathValue("child")); err != nil {
		fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) setStep(w http.ResponseWriter, r *http.Request, _ *auth.Principal, a *workspace.Access) {
	var in struct {
		Done bool `json:"done"`
	}
	if !decode(w, r, &in) {
		return
	}
	index, err := strconv.Atoi(r.PathValue("index"))
	if err != nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "errors.not_found")
		return
	}
	x, err := s.Workspace.SetStep(r.Context(), a, r.PathValue("id"), index, in.Done)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, x)
}
