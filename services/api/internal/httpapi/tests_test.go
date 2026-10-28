package httpapi

import (
	"testing"
)

// The full loop: adopting a starter starts a two-week test; the founder
// tracks contacts, steps and notes; deciding closes the test, moves the tested
// assumption and offers the next one; nothing is visible to another workspace.
func TestTwoWeekTestLoop(t *testing.T) {
	env := newEnv(t)
	c, _ := env.signup(t, "loop", true)
	if st := c.do("PUT", "/api/v1/profile", map[string]any{"country_code": "LB", "skills": []string{"sales"}}, nil); st != 200 {
		t.Fatalf("profile: %d", st)
	}
	var started map[string]any
	c.do("POST", "/api/v1/idea-starters", nil, &started, "Idempotency-Key", "loop-000001")
	batch := waitBatch(t, c, started["id"].(string))
	var adopted map[string]any
	if st := c.do("POST", "/api/v1/idea-starters/"+batch["id"].(string)+"/adopt", map[string]any{"index": 0, "locale": "ar"}, &adopted); st != 201 {
		t.Fatalf("adopt: %d %v", st, adopted)
	}
	testID, _ := adopted["experiment_id"].(string)
	if testID == "" {
		t.Fatalf("adopting did not start a test: %v", adopted)
	}

	var view map[string]any
	if st := c.do("GET", "/api/v1/tests/"+testID, nil, &view); st != 200 {
		t.Fatalf("get test: %d", st)
	}
	x := view["experiment"].(map[string]any)
	if x["status"] != "running" || view["day"] != 1.0 || view["days"] != 14.0 || len(x["steps"].([]any)) != 3 {
		t.Fatalf("new test: day=%v days=%v experiment=%v", view["day"], view["days"], x)
	}
	if x["target_successes"] != 3.0 || x["target_contacts"] != 10.0 || view["assumption"] == nil {
		t.Fatalf("target or tested assumption missing: %v / %v", x, view["assumption"])
	}

	outsider, _ := env.signup(t, "loop-outsider", true)
	if st := outsider.do("GET", "/api/v1/tests/"+testID, nil, nil); st != 404 {
		t.Fatalf("outsider read the test: %d", st)
	}
	if st := outsider.do("POST", "/api/v1/tests/"+testID+"/contacts", map[string]any{"label": "x"}, nil); st != 404 {
		t.Fatalf("outsider added a contact: %d", st)
	}

	var contact map[string]any
	if st := c.do("POST", "/api/v1/tests/"+testID+"/contacts", map[string]any{"label": "R.K. bakery", "channel": "WhatsApp"}, &contact); st != 201 || contact["stage"] != "contacted" {
		t.Fatalf("add contact: %d %v", st, contact)
	}
	cid := contact["id"].(string)
	if st := c.do("PATCH", "/api/v1/tests/"+testID+"/contacts/"+cid, map[string]any{"stage": "bought"}, nil); st != 422 {
		t.Fatalf("unknown stage accepted: %d", st)
	}
	if st := c.do("PATCH", "/api/v1/tests/"+testID+"/contacts/"+cid, map[string]any{"stage": "paid"}, nil); st != 200 {
		t.Fatalf("move contact: %d", st)
	}
	if st := c.do("PUT", "/api/v1/tests/"+testID+"/steps/0", map[string]any{"done": true}, nil); st != 200 {
		t.Fatalf("tick step: %d", st)
	}
	if st := c.do("PUT", "/api/v1/tests/"+testID+"/steps/9", map[string]any{"done": true}, nil); st != 422 {
		t.Fatalf("step out of range: %d", st)
	}
	if st := c.do("POST", "/api/v1/tests/"+testID+"/notes", map[string]any{"summary": "Paid a deposit after seeing the sample."}, nil); st != 422 {
		t.Fatalf("note without rights ack: %d", st)
	}
	if st := c.do("POST", "/api/v1/tests/"+testID+"/notes", map[string]any{"summary": "Paid a deposit after seeing the sample.", "contact_id": cid, "rights_ack": true}, nil); st != 201 {
		t.Fatalf("add note: %d", st)
	}

	c.do("GET", "/api/v1/tests/"+testID, nil, &view)
	if view["stages"].(map[string]any)["paid"] != 1.0 || len(view["notes"].([]any)) != 1 || view["contacts"].([]any)[0].(map[string]any)["notes"] != 1.0 {
		t.Fatalf("tracker after actions: %v", view)
	}
	if !view["experiment"].(map[string]any)["steps"].([]any)[0].(map[string]any)["done"].(bool) {
		t.Fatal("step not ticked")
	}
	var evidence map[string]any
	c.do("GET", "/api/v1/projects/"+adopted["id"].(string)+"/evidence", nil, &evidence)
	if len(evidence["evidence"].([]any)) != 1 {
		t.Fatalf("note not saved as project evidence: %v", evidence)
	}

	var today map[string]any
	c.do("GET", "/api/v1/today", nil, &today)
	tests := today["tests"].([]any)
	week := today["week"].(map[string]any)
	if len(tests) != 1 || tests[0].(map[string]any)["contacts"] != 1.0 || week["contacts_added"] != 1.0 || week["notes_logged"] != 1.0 {
		t.Fatalf("today: %v", today)
	}
	var otherToday map[string]any
	outsider.do("GET", "/api/v1/today", nil, &otherToday)
	if len(otherToday["tests"].([]any)) != 0 {
		t.Fatal("another workspace's test appeared on Today")
	}

	var decided map[string]any
	if st := c.do("POST", "/api/v1/tests/"+testID+"/decide", map[string]any{"decision": "proceed", "rationale": "One deposit and strong interest from two more."}, &decided); st != 201 {
		t.Fatalf("decide: %d %v", st, decided)
	}
	if decided["next_assumption"] == nil {
		t.Fatalf("no next assumption offered: %v", decided)
	}
	c.do("GET", "/api/v1/tests/"+testID, nil, &view)
	x = view["experiment"].(map[string]any)
	if x["status"] != "completed" || x["result_summary"] == nil || view["decision"] == nil {
		t.Fatalf("test after decision: %v", view)
	}
	var as map[string]any
	c.do("GET", "/api/v1/projects/"+adopted["id"].(string)+"/assumptions", nil, &as)
	supported := 0
	for _, a := range as["assumptions"].([]any) {
		if a.(map[string]any)["status"] == "supported" {
			supported++
		}
	}
	if supported != 1 {
		t.Fatalf("tested assumption not marked supported: %v", as)
	}
	if st := c.do("POST", "/api/v1/tests/"+testID+"/contacts", map[string]any{"label": "late"}, nil); st != 409 {
		t.Fatalf("contact added to a decided test: %d", st)
	}
	c.do("GET", "/api/v1/today", nil, &today)
	if len(today["tests"].([]any)) != 0 || today["week"].(map[string]any)["decisions"] != 1.0 {
		t.Fatalf("today after decision: %v", today)
	}

	next := decided["next_assumption"].(map[string]any)
	var nextTest map[string]any
	if st := c.do("POST", "/api/v1/projects/"+adopted["id"].(string)+"/tests", map[string]any{
		"hypothesis": next["statement"], "method": "Ask 10 owners to pay for a second month", "success_threshold": "4 of 10 owners pay again",
		"steps": []string{"List last month's buyers", "Offer month two", "Record who pays"}, "assumption_id": next["id"],
	}, &nextTest); st != 201 || nextTest["status"] != "running" || nextTest["target_successes"] != 4.0 {
		t.Fatalf("start next test: %d %v", st, nextTest)
	}
}
