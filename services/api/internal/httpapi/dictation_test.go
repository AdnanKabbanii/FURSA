package httpapi

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"

	"github.com/fursa/fursa/services/api/internal/auth"
	"github.com/fursa/fursa/services/api/internal/speech"
	"github.com/fursa/fursa/services/api/internal/workspace"
)

type fakeGranter struct{ fail bool }

func (f *fakeGranter) Grant(context.Context) (speech.Token, error) {
	if f.fail {
		return speech.Token{}, errors.New("provider down")
	}
	return speech.Token{AccessToken: "jwt", ExpiresIn: 30}, nil
}

func newDictationEnv(t *testing.T, g speech.Granter) *testEnv {
	t.Helper()
	mail := &auth.DevMailer{}
	ws := &workspace.Service{Pool: pool, Mailer: mail, AppURL: "http://app.test"}
	api := &Server{Pool: pool, Auth: &auth.Service{Pool: pool, Mailer: mail, AppURL: "http://app.test"}, Workspace: ws, DevMailer: mail, AI: fakeAI{}, Speech: g}
	srv := httptest.NewServer(api.Handler())
	t.Cleanup(srv.Close)
	return &testEnv{srv: srv, mail: mail, ws: ws}
}

func startDictation(c *client) (int, map[string]any) {
	c.t.Helper()
	var res map[string]any
	st := c.do("POST", "/api/v1/dictation/sessions", map[string]string{"language": "en"}, &res)
	return st, res
}

func TestDictationNeedsProviderAndVerifiedEmail(t *testing.T) {
	off := newEnv(t)
	c, _ := off.signup(t, "off", true)
	if st, res := startDictation(c); st != 503 || errCode(res) != "DICTATION_UNAVAILABLE" {
		t.Fatalf("no provider: %d %v", st, res)
	}

	env := newDictationEnv(t, &fakeGranter{})
	u, _ := env.signup(t, "unverified", false)
	if st, res := startDictation(u); st != 403 || errCode(res) != "EMAIL_NOT_VERIFIED" {
		t.Fatalf("unverified: %d %v", st, res)
	}
}

// The free plan allows 600 seconds a period; each session reserves up to 300.
func TestDictationReservesAndChargesElapsedTime(t *testing.T) {
	env := newDictationEnv(t, &fakeGranter{})
	c, _ := env.signup(t, "owner", true)

	st, first := startDictation(c)
	if st != 201 || first["max_seconds"] != float64(300) || first["token"] != "jwt" || first["language_code"] != "en" || first["model"] != "nova-3" {
		t.Fatalf("first: %d %v", st, first)
	}
	if st, res := startDictation(c); st != 201 || res["max_seconds"] != float64(300) {
		t.Fatalf("second: %d %v", st, res)
	}
	if st, res := startDictation(c); st != 429 || errCode(res) != "DICTATION_QUOTA_EXHAUSTED" {
		t.Fatalf("over the cap: %d %v", st, res)
	}

	// Finishing charges only the seconds since the token was issued and
	// frees the rest for the next session.
	var fin map[string]int
	path := "/api/v1/dictation/sessions/" + first["id"].(string) + "/finish"
	if st := c.do("POST", path, nil, &fin); st != 200 || fin["charged_seconds"] > 5 {
		t.Fatalf("finish: %d %v", st, fin)
	}
	var again map[string]int
	if st := c.do("POST", path, nil, &again); st != 200 || again["charged_seconds"] != fin["charged_seconds"] {
		t.Fatalf("finish twice: %d %v (first %v)", st, again, fin)
	}
	if st, res := startDictation(c); st != 201 || res["max_seconds"].(float64) < 290 {
		t.Fatalf("after finish: %d %v", st, res)
	}

	var me map[string]any
	c.do("GET", "/api/v1/me", nil, &me)
	usage := me["usage"].(map[string]any)
	if usage["dictation_seconds_limit"] != float64(600) || usage["dictation_seconds_used"].(float64) < 590 {
		t.Fatalf("usage: %v", usage)
	}

	// Another workspace cannot finish (or probe) this session.
	other, _ := env.signup(t, "other", true)
	if st := other.do("POST", path, nil, nil); st != 404 {
		t.Fatalf("cross-workspace finish: %d", st)
	}
}

func TestDictationProviderFailureReturnsReservation(t *testing.T) {
	g := &fakeGranter{fail: true}
	env := newDictationEnv(t, g)
	c, _ := env.signup(t, "owner", true)
	for range 3 {
		if st, res := startDictation(c); st != 502 || errCode(res) != "DICTATION_FAILED" {
			t.Fatalf("provider down: %d %v", st, res)
		}
	}
	g.fail = false
	if st, res := startDictation(c); st != 201 || res["max_seconds"] != float64(300) {
		t.Fatalf("after recovery: %d %v", st, res)
	}
}
