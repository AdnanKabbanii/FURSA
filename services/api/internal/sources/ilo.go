package sources

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

// ILOSTAT fetches unemployment rates from the ILO data API.
type ILOSTAT struct{}

func (ILOSTAT) SourceID() string { return "ilostat" }

const iloCaveatEN = "ILO survey-based estimate. Survey years vary by country and may be several years old."
const iloCaveatAR = "تقدير منظمة العمل الدولية مبني على مسوح. تختلف سنوات المسح بين البلدان وقد تكون قديمة."

// iloSeries maps our indicator to an ILO indicator plus the classification
// values that select a single series from the response.
var iloSeries = []struct {
	Indicator
	iloID    string
	sex      string
	classif1 string
}{
	{
		Indicator: Indicator{ID: "ilostat:UNE_RT_15PLUS", SourceID: "ilostat", ExternalCode: "UNE_DEAP_SEX_AGE_RT_A/SEX_T/AGE_YTHADULT_YGE15",
			LabelEN: "Unemployment rate, age 15+ (%)", LabelAR: "معدل البطالة، الأعمار ١٥ فأكثر (٪)",
			Unit: "percent", Category: "labour", SignalClass: "context", CaveatEN: iloCaveatEN, CaveatAR: iloCaveatAR},
		iloID: "UNE_DEAP_SEX_AGE_RT_A", sex: "SEX_T", classif1: "AGE_YTHADULT_YGE15",
	},
	{
		Indicator: Indicator{ID: "ilostat:UNE_RT_15_24", SourceID: "ilostat", ExternalCode: "UNE_DEAP_SEX_AGE_RT_A/SEX_T/AGE_YTHADULT_Y15-24",
			LabelEN: "Youth unemployment rate, age 15-24 (%)", LabelAR: "معدل بطالة الشباب، الأعمار ١٥-٢٤ (٪)",
			Unit: "percent", Category: "labour", SignalClass: "context", CaveatEN: iloCaveatEN, CaveatAR: iloCaveatAR},
		iloID: "UNE_DEAP_SEX_AGE_RT_A", sex: "SEX_T", classif1: "AGE_YTHADULT_Y15-24",
	},
	{
		Indicator: Indicator{ID: "ilostat:NEET_RT", SourceID: "ilostat", ExternalCode: "EIP_NEET_SEX_RT_A/SEX_T",
			LabelEN: "Youth not in employment, education or training (% of ages 15-24)", LabelAR: "الشباب خارج العمل والتعليم والتدريب (٪ من الأعمار ١٥-٢٤)",
			Unit: "percent", Category: "labour", SignalClass: "context", CaveatEN: iloCaveatEN, CaveatAR: iloCaveatAR},
		iloID: "EIP_NEET_SEX_RT_A", sex: "SEX_T", classif1: "",
	},
	{
		Indicator: Indicator{ID: "ilostat:INFORMAL_RT", SourceID: "ilostat", ExternalCode: "EMP_NIFL_SEX_RT_A/SEX_T",
			LabelEN: "Informal employment rate (% of total employment)", LabelAR: "معدل العمالة غير الرسمية (٪ من إجمالي التوظيف)",
			Unit: "percent", Category: "labour", SignalClass: "context", CaveatEN: iloCaveatEN, CaveatAR: iloCaveatAR},
		iloID: "EMP_NIFL_SEX_RT_A", sex: "SEX_T", classif1: "",
	},
	{
		Indicator: Indicator{ID: "ilostat:EMP_POP_15PLUS", SourceID: "ilostat", ExternalCode: "EMP_DWAP_SEX_AGE_RT_A/SEX_T/AGE_YTHADULT_YGE15",
			LabelEN: "Employment-to-population ratio, age 15+ (%)", LabelAR: "نسبة العاملين إلى السكان، الأعمار ١٥ فأكثر (٪)",
			Unit: "percent", Category: "labour", SignalClass: "context", CaveatEN: iloCaveatEN, CaveatAR: iloCaveatAR},
		iloID: "EMP_DWAP_SEX_AGE_RT_A", sex: "SEX_T", classif1: "AGE_YTHADULT_YGE15",
	},
}

func (ILOSTAT) Indicators() []Indicator {
	out := make([]Indicator, len(iloSeries))
	for i, s := range iloSeries {
		out[i] = s.Indicator
	}
	return out
}

type iloRow struct {
	RefArea  string       `json:"ref_area"`
	Sex      string       `json:"sex"`
	Classif1 string       `json:"classif1"`
	Time     string       `json:"time"`
	Value    *json.Number `json:"obs_value"`
	Status   string       `json:"obs_status"`
}

func (ILOSTAT) Fetch(ctx context.Context, c *Client, markets []Market) (Result, error) {
	var res Result
	// Same 15-year window as the World Bank connector.
	minYear := time.Now().UTC().Year() - 15
	// One request per (ILO indicator, country); series share the ILO indicator.
	fetched := map[string][]iloRow{}
	for _, m := range markets {
		for _, s := range iloSeries {
			key := s.iloID + "/" + m.ISO3
			rows, ok := fetched[key]
			if !ok {
				u := fmt.Sprintf("https://rplumber.ilo.org/data/indicator/?id=%s&ref_area=%s&format=.json",
					url.QueryEscape(s.iloID), url.QueryEscape(m.ISO3))
				if err := c.GetJSON(ctx, u, &rows); err != nil {
					return res, err
				}
				fetched[key] = rows
			}
			// ILO may return several sources for one year; keep the first seen.
			seen := map[string]bool{}
			for _, r := range rows {
				if y, err := strconv.Atoi(r.Time); err != nil || y < minYear {
					continue
				}
				if r.Sex != s.sex || r.Classif1 != s.classif1 || seen[r.Time] {
					continue
				}
				seen[r.Time] = true
				var v *string
				if r.Value != nil {
					v = strPtr(r.Value.String())
				}
				res.Observations = append(res.Observations, Observation{
					IndicatorID: s.ID, CountryCode: m.CountryCode, Period: r.Time, Value: v,
					ProviderStatus: r.Status,
					SourceURL:      "https://ilostat.ilo.org/data/country-profiles/",
				})
			}
		}
	}
	return res, nil
}
