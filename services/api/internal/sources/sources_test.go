package sources

import "testing"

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
