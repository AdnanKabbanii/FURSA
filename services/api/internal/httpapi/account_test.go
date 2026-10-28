package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fursa/fursa/services/api/internal/ai"
	"github.com/fursa/fursa/services/api/internal/auth"
	"github.com/fursa/fursa/services/api/internal/workspace"
)

const pw = "correct horse battery"

type testEnv struct {
	srv  *httptest.Server
	mail *auth.DevMailer
	ws   *workspace.Service
}

func newEnv(t *testing.T) *testEnv { return newEnvWithAI(t, fakeAI{}) }

func newEnvWithAI(t *testing.T, completer fakeAI) *testEnv {
	t.Helper()
	mail := &auth.DevMailer{}
	ws := &workspace.Service{Pool: pool, Mailer: mail, AppURL: "http://app.test"}
	api := &Server{Pool: pool, Auth: &auth.Service{Pool: pool, Mailer: mail, AppURL: "http://app.test"}, Workspace: ws, DevMailer: mail, AI: completer}
	srv := httptest.NewServer(api.Handler())
	t.Cleanup(srv.Close)
	return &testEnv{srv: srv, mail: mail, ws: ws}
}

type client struct {
	t    *testing.T
	env  *testEnv
	http *http.Client
}

func (e *testEnv) client(t *testing.T) *client {
	jar, _ := cookiejar.New(nil)
	return &client{t: t, env: e, http: &http.Client{Jar: jar}}
}

// do sends JSON and decodes a JSON response into out (if non-nil).
func (c *client) do(method, path string, body any, out any, headers ...string) int {
	c.t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, c.env.srv.URL+path, r)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	res, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	if out != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			c.t.Fatalf("%s %s: decode %q: %v", method, path, raw, err)
		}
	}
	return res.StatusCode
}

func errCode(m map[string]any) string {
	e, _ := m["error"].(map[string]any)
	s, _ := e["code"].(string)
	return s
}

var tokenRe = regexp.MustCompile(`token=([A-Za-z0-9_-]+)`)

func (e *testEnv) lastToken(t *testing.T, to, template string) string {
	t.Helper()
	for _, m := range e.mail.Recent(to) {
		if m.Template == template {
			if g := tokenRe.FindStringSubmatch(m.Text); g != nil {
				return g[1]
			}
		}
	}
	t.Fatalf("no %s email for %s", template, to)
	return ""
}

func uniqueEmail(t *testing.T, who string) string {
	return strings.ToLower(fmt.Sprintf("%s.%s@example.com", who, regexp.MustCompile(`[^a-zA-Z0-9]`).ReplaceAllString(t.Name(), "")))
}

// signup creates an account and returns a logged-in client.
func (e *testEnv) signup(t *testing.T, who string, verify bool) (*client, string) {
	t.Helper()
	c := e.client(t)
	email := uniqueEmail(t, who)
	var res map[string]any
	if st := c.do("POST", "/api/v1/auth/signup", map[string]string{"email": email, "password": pw, "locale": "en"}, &res); st != 202 || res["authenticated"] != true {
		t.Fatalf("signup %s: %d %v", email, st, res)
	}
	if verify {
		if st := c.do("POST", "/api/v1/auth/verify-email", map[string]string{"token": e.lastToken(t, email, "verify_email")}, nil); st != 200 {
			t.Fatalf("verify: %d", st)
		}
	}
	return c, email
}

const idea = "A simple order inbox that turns WhatsApp messages into a daily order list for home food sellers in Lebanon."

func (c *client) newProject() string {
	c.t.Helper()
	var p map[string]any
	if st := c.do("POST", "/api/v1/projects", map[string]any{"idea": idea, "buyer_segment": "Home food sellers", "country_code": "LB"}, &p); st != 201 {
		c.t.Fatalf("create project: %d %v", st, p)
	}
	return p["id"].(string)
}

func TestSignupLoginLogout(t *testing.T) {
	env := newEnv(t)
	c, email := env.signup(t, "a", false)
	var me map[string]any
	if st := c.do("GET", "/api/v1/me", nil, &me); st != 200 {
		t.Fatalf("me after signup: %d", st)
	}
	if me["user"].(map[string]any)["email_verified"] != false || me["plan"].(map[string]any)["code"] != "free" {
		t.Fatalf("unexpected me: %v", me)
	}
	if st := c.do("POST", "/api/v1/auth/logout", nil, nil); st != 204 {
		t.Fatalf("logout: %d", st)
	}
	if st := c.do("GET", "/api/v1/me", nil, nil); st != 401 {
		t.Fatalf("me after logout: %d", st)
	}
	var res map[string]any
	if st := c.do("POST", "/api/v1/auth/login", map[string]string{"email": email, "password": "wrong password!!"}, &res); st != 401 || errCode(res) != "INVALID_CREDENTIALS" {
		t.Fatalf("wrong password: %d %v", st, res)
	}
	if st := c.do("POST", "/api/v1/auth/login", map[string]string{"email": "nobody@example.com", "password": pw}, &res); st != 401 || errCode(res) != "INVALID_CREDENTIALS" {
		t.Fatalf("unknown email must look identical: %d %v", st, res)
	}
	if st := c.do("POST", "/api/v1/auth/login", map[string]string{"email": strings.ToUpper(email), "password": pw}, nil); st != 200 {
		t.Fatalf("login (email case-insensitive): %d", st)
	}
	if st := c.do("GET", "/api/v1/me", nil, nil); st != 200 {
		t.Fatalf("me after login: %d", st)
	}
}

func TestSignupWithExistingEmailDoesNotSignIn(t *testing.T) {
	env := newEnv(t)
	_, email := env.signup(t, "a", false)
	other := env.client(t)
	var res map[string]any
	if st := other.do("POST", "/api/v1/auth/signup", map[string]string{"email": email, "password": "another password"}, &res); st != 202 || res["authenticated"] != false {
		t.Fatalf("duplicate signup: %d %v", st, res)
	}
	if st := other.do("GET", "/api/v1/me", nil, nil); st != 401 {
		t.Fatalf("duplicate signup produced a session: %d", st)
	}
	env.lastToken(t, email, "verify_email") // original still there
	found := false
	for _, m := range env.mail.Recent(email) {
		found = found || m.Template == "already_registered"
	}
	if !found {
		t.Fatal("owner was not told about the sign-up attempt")
	}
}

func TestPasswordResetSignsOutEverywhereAndTokenIsSingleUse(t *testing.T) {
	env := newEnv(t)
	oldDevice, email := env.signup(t, "a", false)
	newDevice := env.client(t)
	if st := newDevice.do("POST", "/api/v1/auth/password/forgot", map[string]string{"email": email}, nil); st != 202 {
		t.Fatalf("forgot: %d", st)
	}
	if st := newDevice.do("POST", "/api/v1/auth/password/forgot", map[string]string{"email": "unknown@example.com"}, nil); st != 202 {
		t.Fatalf("forgot for unknown email must look the same: %d", st)
	}
	token := env.lastToken(t, email, "reset_password")
	if st := newDevice.do("POST", "/api/v1/auth/password/reset", map[string]string{"token": token, "password": "brand new password"}, nil); st != 200 {
		t.Fatalf("reset: %d", st)
	}
	if st := oldDevice.do("GET", "/api/v1/me", nil, nil); st != 401 {
		t.Fatalf("old session survived reset: %d", st)
	}
	var me map[string]any
	newDevice.do("GET", "/api/v1/me", nil, &me)
	if me["user"].(map[string]any)["email_verified"] != true {
		t.Fatal("completing a reset link should verify the email")
	}
	var res map[string]any
	if st := env.client(t).do("POST", "/api/v1/auth/password/reset", map[string]string{"token": token, "password": "third password!!"}, &res); st != 400 || errCode(res) != "INVALID_TOKEN" {
		t.Fatalf("reused reset token: %d %v", st, res)
	}
	if st := env.client(t).do("POST", "/api/v1/auth/login", map[string]string{"email": email, "password": pw}, nil); st != 401 {
		t.Fatalf("old password still works: %d", st)
	}
}

func TestWeakPasswordAndBadEmailRejected(t *testing.T) {
	env := newEnv(t)
	c := env.client(t)
	var res map[string]any
	if st := c.do("POST", "/api/v1/auth/signup", map[string]string{"email": uniqueEmail(t, "a"), "password": "short"}, &res); st != 422 || errCode(res) != "WEAK_PASSWORD" {
		t.Fatalf("weak password: %d %v", st, res)
	}
	if st := c.do("POST", "/api/v1/auth/signup", map[string]string{"email": "not-an-email", "password": pw}, &res); st != 422 || errCode(res) != "INVALID_EMAIL" {
		t.Fatalf("bad email: %d %v", st, res)
	}
}

func TestCrossSiteMutationIsRejected(t *testing.T) {
	env := newEnv(t)
	c, _ := env.signup(t, "a", false)
	st := c.do("POST", "/api/v1/projects", map[string]any{"idea": idea, "buyer_segment": "x y", "country_code": "LB"}, nil,
		"Sec-Fetch-Site", "cross-site", "Origin", "https://evil.example")
	if st != 403 {
		t.Fatalf("cross-site POST: %d, want 403", st)
	}
	if st := c.do("GET", "/api/v1/projects", nil, nil); st != 200 {
		t.Fatalf("own GET: %d", st)
	}
}

func TestOtherWorkspaceDataIsInvisible(t *testing.T) {
	env := newEnv(t)
	alice, _ := env.signup(t, "alice", true)
	bob, _ := env.signup(t, "bob", true)
	project := alice.newProject()
	var ev, as map[string]any
	alice.do("POST", "/api/v1/projects/"+project+"/evidence", map[string]any{"source_type": "interview", "observed_on": "2026-09-01",
		"country_code": "LB", "summary": "Private interview note.", "rights_ack": true}, &ev)
	alice.do("POST", "/api/v1/projects/"+project+"/assumptions", map[string]any{"statement": "Sellers lose orders weekly"}, &as)

	checks := []struct {
		method, path string
		body         any
	}{
		{"GET", "/api/v1/projects/" + project, nil},
		{"GET", "/api/v1/projects/" + project + "/evidence", nil},
		{"POST", "/api/v1/projects/" + project + "/evidence", map[string]any{"source_type": "other", "observed_on": "2026-09-01", "country_code": "LB", "summary": "x", "rights_ack": true}},
		{"PATCH", "/api/v1/projects/" + project + "/assumptions/" + as["id"].(string), map[string]any{"statement": "hijacked", "risk": "low", "status": "supported"}},
		{"DELETE", "/api/v1/projects/" + project + "/evidence/" + ev["id"].(string), nil},
		{"POST", "/api/v1/projects/" + project + "/archive", nil},
		{"GET", "/api/v1/projects/not-a-uuid", nil},
	}
	for _, ck := range checks {
		if st := bob.do(ck.method, ck.path, ck.body, nil); st != 404 {
			t.Errorf("bob %s %s: %d, want 404", ck.method, ck.path, st)
		}
	}
	var list map[string]any
	bob.do("GET", "/api/v1/projects", nil, &list)
	if n := len(list["projects"].([]any)); n != 0 {
		t.Fatalf("bob sees %d projects", n)
	}
	var evs map[string]any
	alice.do("GET", "/api/v1/projects/"+project+"/evidence", nil, &evs)
	if n := len(evs["evidence"].([]any)); n != 1 {
		t.Fatalf("alice's evidence changed by bob: %d items", n)
	}
}

func TestFreePlanCapsActiveProjects(t *testing.T) {
	env := newEnv(t)
	c, _ := env.signup(t, "a", true)
	first := c.newProject()
	var res map[string]any
	if st := c.do("POST", "/api/v1/projects", map[string]any{"idea": idea, "buyer_segment": "Second", "country_code": "SA"}, &res); st != 403 || errCode(res) != "ACTIVE_PROJECT_LIMIT" {
		t.Fatalf("second active project on Free: %d %v", st, res)
	}
	if st := c.do("POST", "/api/v1/projects/"+first+"/archive", nil, nil); st != 200 {
		t.Fatalf("archive: %d", st)
	}
	c.newProject()
	if st := c.do("POST", "/api/v1/projects/"+first+"/resume", nil, &res); st != 403 || errCode(res) != "ACTIVE_PROJECT_LIMIT" {
		t.Fatalf("resume over cap: %d %v", st, res)
	}
	if st := c.do("POST", "/api/v1/projects/"+first+"/assessments", nil, &res, "Idempotency-Key", "key-0001"); st != 403 && st != 409 {
		t.Fatalf("assessment on archived Free project: %d %v", st, res)
	}
}

// fakeAI completes every assessment with a research-gap result. A non-nil
// gate holds idea drafting until the test closes it.
type fakeAI struct {
	fail bool
	gate chan struct{}
}

func (f fakeAI) Complete(ctx context.Context, model string, req ai.Request) (ai.Response, error) {
	if f.fail {
		return ai.Response{}, errors.New("provider down")
	}
	if f.gate != nil && req.SchemaName == "idea_starters" {
		select {
		case <-f.gate:
		case <-ctx.Done():
			return ai.Response{}, ctx.Err()
		}
	}
	var body any
	switch req.SchemaName {
	case "assessment":
		body = map[string]any{"evidence_status": "insufficient", "summary_ar": "لا توجد أدلة كافية بعد.", "claims": []any{},
			"contradictions_ar": []any{}, "unknowns_ar": []any{"حجم المشكلة"}, "metrics": map[string]any{},
			"next_experiment": map[string]any{"method": "interviews", "sample_size": nil, "success_threshold_ar": "عتبة", "rationale_ar": "سبب"}}
	case "support_check":
		body = map[string]any{"claims": []any{}, "summary_supported": true, "summary_issue": ""}
	case "translation":
		body = map[string]any{"summary_en": "Not enough evidence yet.", "claims_en": []any{}, "contradictions_en": []any{}, "unknowns_en": []any{"x"}, "success_threshold_en": "t", "rationale_en": "r"}
	case "idea_starters":
		st := map[string]any{"title_ar": "خدمة تنظيم طلبات المطاعم", "title_en": "Order handling for restaurants", "buyer_ar": "المطاعم الصغيرة", "buyer_en": "Small restaurants",
			"problem_ar": "قد تفقد المطاعم الصغيرة طلبات الهاتف في أوقات الذروة.", "problem_en": "Small restaurants may lose phone orders at peak times.",
			"fit_ar": "يناسب خبرتك في المبيعات.", "fit_en": "Fits your sales experience.", "context_fact_ids": []any{},
			"unknowns_ar": []any{"الاستعداد للدفع غير معروف"}, "unknowns_en": []any{"Willingness to pay is unknown"},
			"riskiest_assumption_ar": "المطاعم تخسر طلبات بشكل متكرر", "riskiest_assumption_en": "Restaurants lose orders often",
			"first_test_ar": "مقابلة مطاعم", "first_test_en": "Contact 10 restaurants", "success_threshold_ar": "٣ من ١٠ مطاعم يدفعون عربوناً", "success_threshold_en": "3 of 10 restaurants pay a deposit",
			"steps_ar": []any{"زيارة مطاعم", "عرض نموذج", "طلب عربون"}, "steps_en": []any{"Visit restaurants", "Show a sample", "Ask for a deposit"},
			"channels_ar": []any{"المطاعم القريبة"}, "channels_en": []any{"Nearby restaurants"},
			"first_message_ar": "مرحباً، كيف تستقبلون الطلبات؟", "first_message_en": "Hello, how do you take orders?",
			"alternatives_ar": []any{"دفتر ورقي"}, "alternatives_en": []any{"A paper notebook"}}
		body = map[string]any{"starters": []any{st, st, st}}
	case "starter_check":
		body = map[string]any{"starters": []any{
			map[string]any{"index": 0, "supported": true, "reason": "ok"},
			map[string]any{"index": 1, "supported": true, "reason": "ok"},
			map[string]any{"index": 2, "supported": true, "reason": "ok"},
		}}
	}
	b, _ := json.Marshal(body)
	return ai.Response{Text: string(b), CostUSD: 0.001}, nil
}

func usage(c *client) map[string]any {
	var me map[string]any
	c.do("GET", "/api/v1/me", nil, &me)
	return me["usage"].(map[string]any)
}

func TestAssessmentQuotaIdempotencyAndSettlement(t *testing.T) {
	env := newEnv(t)
	c, email := env.signup(t, "a", false)
	project := c.newProject()
	var res map[string]any
	if st := c.do("POST", "/api/v1/projects/"+project+"/assessments", nil, &res, "Idempotency-Key", "key-0001"); st != 403 || errCode(res) != "PLAN_EXCLUDES_ASSESSMENTS" {
		t.Fatalf("Free plan assessment: %d %v", st, res)
	}
	if _, err := env.ws.SetPlan(context.Background(), email, "explorer"); err != nil {
		t.Fatal(err)
	}
	if st := c.do("POST", "/api/v1/projects/"+project+"/assessments", nil, &res, "Idempotency-Key", "key-0001"); st != 403 || errCode(res) != "EMAIL_NOT_VERIFIED" {
		t.Fatalf("unverified assessment: %d %v", st, res)
	}
	c.do("POST", "/api/v1/auth/verify-email", map[string]string{"token": env.lastToken(t, email, "verify_email")}, nil)

	var first, again map[string]any
	if st := c.do("POST", "/api/v1/projects/"+project+"/assessments", nil, &first, "Idempotency-Key", "key-0001"); st != 202 {
		t.Fatalf("request: %d %v", st, first)
	}
	if st := c.do("POST", "/api/v1/projects/"+project+"/assessments", nil, &again, "Idempotency-Key", "key-0001"); st != 200 {
		t.Fatalf("same key retry: %d %v", st, again)
	}
	jobID := first["job"].(map[string]any)["id"].(string)
	if again["job"].(map[string]any)["id"] != jobID {
		t.Fatal("retry with the same key created a second job")
	}
	if st := c.do("POST", "/api/v1/projects/"+project+"/assessments", nil, &res, "Idempotency-Key", "key-0002"); st != 409 || errCode(res) != "ASSESSMENT_IN_PROGRESS" {
		t.Fatalf("second job while one is active: %d %v", st, res)
	}
	if u := usage(c); u["assessments_reserved"] != 1.0 || u["assessments_committed"] != 0.0 {
		t.Fatalf("after request: %v", u)
	}

	w := &workspace.Worker{Pool: pool, AI: fakeAI{}}
	if found, err := w.RunOnce(context.Background()); err != nil || !found {
		t.Fatalf("worker: found=%v err=%v", found, err)
	}
	var job map[string]any
	c.do("GET", "/api/v1/jobs/"+jobID, nil, &job)
	if job["state"] != "completed" || job["assessment_id"] == nil {
		t.Fatalf("job after worker: %v", job)
	}
	if u := usage(c); u["assessments_reserved"] != 0.0 || u["assessments_committed"] != 1.0 {
		t.Fatalf("after completion: %v", u)
	}
	var detail map[string]any
	if st := c.do("GET", "/api/v1/assessments/"+job["assessment_id"].(string), nil, &detail); st != 200 || detail["review_status"] != "ai_assisted_unreviewed" {
		t.Fatalf("open assessment: %d %v", st, detail)
	}
	c.do("GET", "/api/v1/assessments/"+job["assessment_id"].(string), nil, nil)
	if u := usage(c); u["assessments_committed"] != 1.0 {
		t.Fatalf("reopening consumed quota: %v", u)
	}
	if st := c.do("POST", "/api/v1/projects/"+project+"/assessments", nil, &res, "Idempotency-Key", "key-0003"); st != 429 || errCode(res) != "QUOTA_EXHAUSTED" {
		t.Fatalf("over quota: %d %v", st, res)
	}
}

func TestFailedOrCancelledAssessmentReleasesQuota(t *testing.T) {
	env := newEnv(t)
	c, email := env.signup(t, "a", true)
	project := c.newProject()
	if _, err := env.ws.SetPlan(context.Background(), email, "founder"); err != nil {
		t.Fatal(err)
	}
	var res map[string]any
	c.do("POST", "/api/v1/projects/"+project+"/assessments", nil, &res, "Idempotency-Key", "fail-0001")
	w := &workspace.Worker{Pool: pool, AI: fakeAI{fail: true}}
	if _, err := w.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	var job map[string]any
	c.do("GET", "/api/v1/jobs/"+res["job"].(map[string]any)["id"].(string), nil, &job)
	if job["state"] != "failed" || job["error"] != "ASSESSMENT_FAILED" {
		t.Fatalf("failed job: %v", job)
	}
	if u := usage(c); u["assessments_reserved"] != 0.0 || u["assessments_committed"] != 0.0 {
		t.Fatalf("failure consumed quota: %v", u)
	}

	c.do("POST", "/api/v1/projects/"+project+"/assessments", nil, &res, "Idempotency-Key", "cancel-0001")
	if st := c.do("POST", "/api/v1/jobs/"+res["job"].(map[string]any)["id"].(string)+"/cancel", nil, &job); st != 200 || job["state"] != "cancelled" {
		t.Fatalf("cancel queued job: %d %v", st, job)
	}
	if u := usage(c); u["assessments_reserved"] != 0.0 || u["assessments_committed"] != 0.0 {
		t.Fatalf("cancellation consumed quota: %v", u)
	}
}

func TestConcurrentRequestsReserveOnce(t *testing.T) {
	env := newEnv(t)
	c, email := env.signup(t, "a", true)
	project := c.newProject()
	if _, err := env.ws.SetPlan(context.Background(), email, "studio"); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	statuses := make([]int, 12)
	for i := range statuses {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			statuses[i] = c.do("POST", "/api/v1/projects/"+project+"/assessments", nil, nil, "Idempotency-Key", fmt.Sprintf("race-%04d", i))
		}(i)
	}
	wg.Wait()
	accepted := 0
	for _, st := range statuses {
		switch st {
		case 202:
			accepted++
		case 409, 429:
		default:
			t.Errorf("unexpected status %d", st)
		}
	}
	if accepted != 1 {
		t.Fatalf("%d concurrent requests accepted, want 1 (statuses %v)", accepted, statuses)
	}
	if u := usage(c); u["assessments_reserved"] != 1.0 {
		t.Fatalf("reserved %v, want 1", u["assessments_reserved"])
	}
}

func TestStudioSeatsAndMemberAccess(t *testing.T) {
	env := newEnv(t)
	owner, ownerEmail := env.signup(t, "owner", true)
	project := owner.newProject()
	member, memberEmail := env.signup(t, "member", true)
	outsider, _ := env.signup(t, "outsider", true)

	var res map[string]any
	if st := owner.do("POST", "/api/v1/workspace/invites", map[string]string{"email": memberEmail}, &res); st != 403 || errCode(res) != "SEAT_LIMIT" {
		t.Fatalf("invite on single-seat plan: %d %v", st, res)
	}
	if _, err := env.ws.SetPlan(context.Background(), ownerEmail, "studio"); err != nil {
		t.Fatal(err)
	}
	if st := owner.do("POST", "/api/v1/workspace/invites", map[string]string{"email": memberEmail}, nil); st != 201 {
		t.Fatalf("invite: %d", st)
	}
	token := env.lastToken(t, memberEmail, "invite")
	if st := outsider.do("POST", "/api/v1/invites/accept", map[string]string{"token": token}, &res); st != 403 || errCode(res) != "INVITE_EMAIL_MISMATCH" {
		t.Fatalf("forwarded invite: %d %v", st, res)
	}
	if st := member.do("POST", "/api/v1/invites/accept", map[string]string{"token": token}, nil); st != 200 {
		t.Fatalf("accept: %d", st)
	}
	if st := member.do("GET", "/api/v1/projects/"+project, nil, nil); st != 200 {
		t.Fatalf("member cannot see workspace project: %d", st)
	}
	if st := member.do("POST", "/api/v1/workspace/invites", map[string]string{"email": "x@example.com"}, nil); st != 403 {
		t.Fatalf("member invited someone: %d", st)
	}
	owner.do("POST", "/api/v1/workspace/invites", map[string]string{"email": "third@example.com"}, nil)
	if st := owner.do("POST", "/api/v1/workspace/invites", map[string]string{"email": "fourth@example.com"}, &res); st != 403 || errCode(res) != "SEAT_LIMIT" {
		t.Fatalf("fourth seat: %d %v", st, res)
	}

	var members map[string]any
	owner.do("GET", "/api/v1/workspace/members", nil, &members)
	var memberID string
	for _, m := range members["members"].([]any) {
		if m.(map[string]any)["email"] == memberEmail {
			memberID = m.(map[string]any)["user_id"].(string)
		}
	}
	if st := owner.do("DELETE", "/api/v1/workspace/members/"+memberID, nil, nil); st != 204 {
		t.Fatalf("remove member: %d", st)
	}
	if st := member.do("GET", "/api/v1/projects/"+project, nil, nil); st != 404 {
		t.Fatalf("removed member still sees project: %d", st)
	}
}

func TestSessionsCanBeListedAndRevoked(t *testing.T) {
	env := newEnv(t)
	laptop, email := env.signup(t, "a", false)
	phone := env.client(t)
	phone.do("POST", "/api/v1/auth/login", map[string]string{"email": email, "password": pw}, nil)
	var list map[string]any
	laptop.do("GET", "/api/v1/auth/sessions", nil, &list)
	if n := len(list["sessions"].([]any)); n != 2 {
		t.Fatalf("%d sessions, want 2", n)
	}
	if st := laptop.do("POST", "/api/v1/auth/sessions/revoke-others", nil, nil); st != 204 {
		t.Fatalf("revoke others: %d", st)
	}
	if st := phone.do("GET", "/api/v1/me", nil, nil); st != 401 {
		t.Fatalf("other device still signed in: %d", st)
	}
	if st := laptop.do("GET", "/api/v1/me", nil, nil); st != 200 {
		t.Fatalf("current device signed out: %d", st)
	}
}

func TestIdeaStartersQuotaIdempotencyAndAdopt(t *testing.T) {
	env := newEnv(t)
	c, _ := env.signup(t, "a", false)
	var res map[string]any
	if st := c.do("POST", "/api/v1/idea-starters", nil, &res, "Idempotency-Key", "ideas-0001"); st != 403 || errCode(res) != "EMAIL_NOT_VERIFIED" {
		t.Fatalf("unverified: %d %v", st, res)
	}
	c2, email := env.signup(t, "b", true)
	c = c2
	_ = email
	if st := c.do("POST", "/api/v1/idea-starters", nil, &res, "Idempotency-Key", "ideas-0001"); st != 409 || errCode(res) != "PROFILE_REQUIRED" {
		t.Fatalf("no profile: %d %v", st, res)
	}
	if st := c.do("PUT", "/api/v1/profile", map[string]any{"country_code": "LB", "skills": []string{"hacking"}}, &res); st != 422 || errCode(res) != "INVALID_INPUT" {
		t.Fatalf("bad skill accepted: %d %v", st, res)
	}
	if st := c.do("PUT", "/api/v1/profile", map[string]any{"country_code": "LB", "skills": []string{"sales"}, "weekly_hours": 15, "budget_band": "under_1k", "goal": "side_income"}, nil); st != 200 {
		t.Fatalf("save profile: %d", st)
	}

	var started map[string]any
	if st := c.do("POST", "/api/v1/idea-starters", nil, &started, "Idempotency-Key", "ideas-0001"); st != 202 || started["status"] != "running" {
		t.Fatalf("generate: %d %v", st, started)
	}
	batch := waitBatch(t, c, started["id"].(string))
	if batch["status"] != "completed" {
		t.Fatalf("batch did not complete: %v", batch)
	}
	progress := batch["progress"].(map[string]any)
	if progress["stage"] != "finishing" || len(progress["drafts"].([]any)) != 3 {
		t.Fatalf("progress after completion: %v", progress)
	}
	for _, d := range progress["drafts"].([]any) {
		if d.(map[string]any)["state"] != "passed" {
			t.Fatalf("draft not marked passed: %v", d)
		}
	}
	roles := map[string]bool{}
	for _, m := range progress["models"].([]any) {
		mm := m.(map[string]any)
		if mm["key"] == "" || mm["provider"] == "" {
			t.Fatalf("model without key or provider: %v", mm)
		}
		roles[mm["role"].(string)] = true
	}
	if !roles["writer"] || !roles["checker"] {
		t.Fatalf("progress models: %v", progress["models"])
	}
	var again map[string]any
	c.do("POST", "/api/v1/idea-starters", nil, &again, "Idempotency-Key", "ideas-0001")
	if again["id"] != batch["id"] {
		t.Fatal("retry with the same key generated a new batch")
	}
	if u := usage(c); u["idea_batches_used"] != 1.0 || u["idea_batches_limit"] != 3.0 {
		t.Fatalf("usage after one batch: %v", u)
	}
	result := batch["result"].(map[string]any)
	if result["label"] != "hypothesis_not_validated" || len(result["starters"].([]any)) != 3 {
		t.Fatalf("result: %v", result)
	}
	for _, key := range []string{"ideas-0002", "ideas-0003"} {
		var b map[string]any
		c.do("POST", "/api/v1/idea-starters", nil, &b, "Idempotency-Key", key)
		waitBatch(t, c, b["id"].(string))
	}
	if st := c.do("POST", "/api/v1/idea-starters", nil, &res, "Idempotency-Key", "ideas-0004"); st != 429 || errCode(res) != "IDEA_QUOTA_EXHAUSTED" {
		t.Fatalf("fourth batch on Free: %d %v", st, res)
	}

	batchID := batch["id"].(string)
	outsider, _ := env.signup(t, "outsider", true)
	if st := outsider.do("GET", "/api/v1/idea-starters/"+batchID, nil, nil); st != 404 {
		t.Fatalf("outsider read another workspace's batch: %d", st)
	}
	if st := c.do("GET", "/api/v1/idea-starters/not-a-uuid", nil, nil); st != 404 {
		t.Fatalf("malformed batch id: %d", st)
	}
	if st := outsider.do("POST", "/api/v1/idea-starters/"+batchID+"/adopt", map[string]any{"index": 0, "locale": "ar"}, nil); st != 404 {
		t.Fatalf("outsider adopted another workspace's starter: %d", st)
	}
	var project map[string]any
	if st := c.do("POST", "/api/v1/idea-starters/"+batchID+"/adopt", map[string]any{"index": 1, "locale": "ar"}, &project); st != 201 {
		t.Fatalf("adopt: %d %v", st, project)
	}
	pid := project["id"].(string)
	var as, ex map[string]any
	c.do("GET", "/api/v1/projects/"+pid+"/assumptions", nil, &as)
	c.do("GET", "/api/v1/projects/"+pid+"/experiments", nil, &ex)
	if n := len(as["assumptions"].([]any)); n < 2 {
		t.Fatalf("adopted project has %d assumptions", n)
	}
	// Nothing is validated: the riskiest assumption is under test and the rest
	// wait untested.
	testing, untested := 0, 0
	for _, a := range as["assumptions"].([]any) {
		switch a.(map[string]any)["status"] {
		case "testing":
			testing++
		case "untested":
			untested++
		default:
			t.Fatalf("adopted assumption marked %v", a.(map[string]any)["status"])
		}
	}
	if testing != 1 || untested < 1 {
		t.Fatalf("adopted assumptions: %d testing, %d untested", testing, untested)
	}
	if n := len(ex["experiments"].([]any)); n != 1 || ex["experiments"].([]any)[0].(map[string]any)["status"] != "running" {
		t.Fatalf("adopted project experiments: %v", ex["experiments"])
	}
	if st := c.do("POST", "/api/v1/idea-starters/"+batchID+"/adopt", map[string]any{"index": 2, "locale": "ar"}, &res); st != 403 || errCode(res) != "ACTIVE_PROJECT_LIMIT" {
		t.Fatalf("second adopt over Free cap: %d %v", st, res)
	}
}

// While a batch runs, its progress is readable and a second request with a
// new key returns the same batch instead of spending another allowance.
func TestIdeaBatchRunsInBackground(t *testing.T) {
	gate := make(chan struct{})
	env := newEnvWithAI(t, fakeAI{gate: gate})
	c, _ := env.signup(t, "bg", true)
	if st := c.do("PUT", "/api/v1/profile", map[string]any{"country_code": "LB"}, nil); st != 200 {
		t.Fatalf("save profile: %d", st)
	}
	var first, second, mid map[string]any
	if st := c.do("POST", "/api/v1/idea-starters", nil, &first, "Idempotency-Key", "bg-000001"); st != 202 {
		t.Fatalf("start: %d %v", st, first)
	}
	id := first["id"].(string)
	c.do("POST", "/api/v1/idea-starters", nil, &second, "Idempotency-Key", "bg-000002")
	if second["id"] != id {
		t.Fatalf("second request started another batch: %v", second)
	}
	c.do("GET", "/api/v1/idea-starters/"+id, nil, &mid)
	// "reading" until the goroutine reports, then "drafting" while the gate holds.
	if stage := mid["progress"].(map[string]any)["stage"]; mid["status"] != "running" || (stage != "reading" && stage != "drafting") {
		t.Fatalf("mid-run batch: %v", mid)
	}
	var list map[string]any
	c.do("GET", "/api/v1/idea-starters", nil, &list)
	if b := list["batches"].([]any); len(b) == 0 || b[0].(map[string]any)["id"] != id {
		t.Fatalf("running batch not listed first: %v", list)
	}
	close(gate)
	if done := waitBatch(t, c, id); done["status"] != "completed" {
		t.Fatalf("batch after gate: %v", done)
	}
	if u := usage(c); u["idea_batches_used"] != 1.0 {
		t.Fatalf("usage: %v", u)
	}
}

func waitBatch(t *testing.T, c *client, id string) map[string]any {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for {
		var b map[string]any
		if st := c.do("GET", "/api/v1/idea-starters/"+id, nil, &b); st != 200 {
			t.Fatalf("get batch: %d %v", st, b)
		}
		if b["status"] != "running" || time.Now().After(deadline) {
			return b
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// The dashboard counts only the caller's workspace, and lists the configured
// AI engine with primary and fallback roles.
func TestDashboardCountsOnlyOwnWorkspace(t *testing.T) {
	env := newEnv(t)
	alice, _ := env.signup(t, "alice", true)
	bob, _ := env.signup(t, "bob", true)
	project := alice.newProject()
	alice.do("POST", "/api/v1/projects/"+project+"/evidence", map[string]any{"source_type": "interview", "observed_on": "2026-09-01",
		"country_code": "LB", "summary": "note", "rights_ack": true}, nil)
	alice.do("POST", "/api/v1/projects/"+project+"/assumptions", map[string]any{"statement": "Sellers lose orders"}, nil)
	alice.do("POST", "/api/v1/projects/"+project+"/decisions", map[string]any{"decision": "investigate", "rationale": "Need more interviews"}, nil)

	var a, b map[string]any
	if st := alice.do("GET", "/api/v1/dashboard", nil, &a); st != 200 {
		t.Fatalf("alice dashboard: %d", st)
	}
	bob.do("GET", "/api/v1/dashboard", nil, &b)
	ev := func(d map[string]any) float64 { return d["evidence"].(map[string]any)["total"].(float64) }
	out := func(d map[string]any, k string) map[string]any {
		return d["outputs"].(map[string]any)[k].(map[string]any)
	}
	if ev(a) != 1 || out(a, "assumptions")["untested"] != 1.0 || out(a, "decisions")["investigate"] != 1.0 {
		t.Fatalf("alice counts wrong: %v", a)
	}
	if ev(b) != 0 || len(out(b, "assumptions")) != 0 || b["outputs"].(map[string]any)["projects_active"] != 0.0 {
		t.Fatalf("bob sees alice's data: %v", b)
	}
	var lb map[string]any
	for _, m := range a["markets"].([]any) {
		if m.(map[string]any)["country_code"] == "LB" {
			lb = m.(map[string]any)
		}
	}
	if lb == nil || lb["projects"] != 1.0 {
		t.Fatalf("LB market projects: %v", lb)
	}
	primary := map[string]bool{}
	for _, m := range a["ai"].(map[string]any)["models"].([]any) {
		mm := m.(map[string]any)
		if mm["primary"] == true {
			primary[mm["key"].(string)] = true
		}
	}
	if !primary["gpt-6-luna"] || !primary["gpt-6.1-sol"] {
		t.Fatalf("engine primaries: %v", primary)
	}
	if len(a["weekly"].([]any)) != 8 {
		t.Fatalf("weekly series length: %d", len(a["weekly"].([]any)))
	}
}
