package sources

import (
	"encoding/json"
	"testing"
)

func TestMonthlyTotalsSumsDaysAndDropsCurrentMonth(t *testing.T) {
	const body = `{"timeline":[{"series":"Article Count","data":[
		{"date":"20260930T000000Z","value":10},
		{"date":"20261001T000000Z","value":4},
		{"date":"20261002T000000Z","value":6.4},
		{"date":"20261026T000000Z","value":99}]}]}`
	var tl gdeltTimeline
	if err := json.Unmarshal([]byte(body), &tl); err != nil {
		t.Fatal(err)
	}
	got := monthlyTotals(tl, "2026-10")
	if len(got) != 1 || got[0].period != "2026-09" || got[0].value != "10" {
		t.Fatalf("current month must be dropped; got %+v", got)
	}
	tl.Timeline[0].Data = tl.Timeline[0].Data[1:3]
	got = monthlyTotals(tl, "2026-11")
	if len(got) != 1 || got[0].period != "2026-10" || got[0].value != "10" {
		t.Fatalf("days must be summed per month and rounded; got %+v", got)
	}
}

func TestMonthlyTotalsEmptyResponseYieldsNothing(t *testing.T) {
	// GDELT answers {} when a query matches nothing: no rows, never zeros.
	var tl gdeltTimeline
	if err := json.Unmarshal([]byte(`{}`), &tl); err != nil {
		t.Fatal(err)
	}
	if got := monthlyTotals(tl, "2026-10"); len(got) != 0 {
		t.Fatalf("empty response must not invent observations: %+v", got)
	}
}

func TestIndicatorsAreContextOnlyAndUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range All() {
		for _, ind := range c.Indicators() {
			if ind.SignalClass != "context" && ind.SignalClass != "supply" {
				t.Errorf("%s: signal class %q would present context as demand", ind.ID, ind.SignalClass)
			}
			if ind.SourceID != c.SourceID() {
				t.Errorf("%s: belongs to %s, not %s", ind.ID, ind.SourceID, c.SourceID())
			}
			if seen[ind.ID] {
				t.Errorf("duplicate indicator %s", ind.ID)
			}
			seen[ind.ID] = true
			if ind.LabelAR == "" || ind.CaveatAR == "" || ind.CaveatEN == "" {
				t.Errorf("%s: missing Arabic label or caveat", ind.ID)
			}
		}
	}
}
