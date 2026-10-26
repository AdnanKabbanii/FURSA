package sources

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// IMFWEO fetches World Economic Outlook series through the IMF SDMX 3.0 API.
type IMFWEO struct{}

func (IMFWEO) SourceID() string { return "imf_weo" }

func (IMFWEO) Indicators() []Indicator {
	return []Indicator{{
		ID: "imf_weo:NGDP_RPCH", SourceID: "imf_weo", ExternalCode: "NGDP_RPCH",
		LabelEN: "Real GDP growth (annual %)", LabelAR: "نمو الناتج المحلي الإجمالي الحقيقي (٪ سنوياً)",
		Unit: "percent", Category: "economy", SignalClass: "context",
		CaveatEN: "IMF World Economic Outlook. Recent years may be staff estimates; future years are projections.",
		CaveatAR: "آفاق الاقتصاد العالمي لصندوق النقد الدولي. قد تكون السنوات الأخيرة تقديرات، والسنوات المقبلة توقعات.",
	}}
}

type sdmxResponse struct {
	Data struct {
		DataSets []struct {
			Series map[string]struct {
				Attributes   []any               `json:"attributes"`
				Observations map[string][]string `json:"observations"`
			} `json:"series"`
		} `json:"dataSets"`
		Structures []struct {
			Dimensions struct {
				Series []struct {
					ID     string `json:"id"`
					Values []struct {
						ID string `json:"id"`
					} `json:"values"`
				} `json:"series"`
				Observation []struct {
					ID     string `json:"id"`
					Values []struct {
						Value string `json:"value"`
					} `json:"values"`
				} `json:"observation"`
			} `json:"dimensions"`
		} `json:"structures"`
	} `json:"data"`
}

func (w IMFWEO) Fetch(ctx context.Context, c *Client, markets []Market) (Result, error) {
	iso3 := make([]string, len(markets))
	byISO3 := map[string]string{}
	for i, m := range markets {
		iso3[i] = m.ISO3
		byISO3[m.ISO3] = m.CountryCode
	}
	currentYear := time.Now().UTC().Year()
	var res Result
	for _, ind := range w.Indicators() {
		u := fmt.Sprintf("https://api.imf.org/external/sdmx/3.0/data/dataflow/IMF.RES/WEO/+/%s.%s.A?dimensionAtObservation=TIME_PERIOD&attributes=dsd&measures=all",
			strings.Join(iso3, "+"), ind.ExternalCode)
		var r sdmxResponse
		if err := c.GetJSON(ctx, u, &r); err != nil {
			return res, err
		}
		if len(r.Data.DataSets) == 0 || len(r.Data.Structures) == 0 {
			return res, fmt.Errorf("imf %s: empty response", ind.ExternalCode)
		}
		dims := r.Data.Structures[0].Dimensions
		countryPos := -1
		for i, d := range dims.Series {
			if d.ID == "COUNTRY" {
				countryPos = i
			}
		}
		if countryPos < 0 || len(dims.Observation) == 0 || dims.Observation[0].ID != "TIME_PERIOD" {
			return res, fmt.Errorf("imf %s: unexpected structure", ind.ExternalCode)
		}
		periods := dims.Observation[0].Values
		source := "https://www.imf.org/en/Publications/WEO"

		keys := make([]string, 0, len(r.Data.DataSets[0].Series))
		for k := range r.Data.DataSets[0].Series {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, key := range keys {
			series := r.Data.DataSets[0].Series[key]
			parts := strings.Split(key, ":")
			idx, err := strconv.Atoi(parts[countryPos])
			if err != nil || idx >= len(dims.Series[countryPos].Values) {
				return res, fmt.Errorf("imf %s: bad series key %q", ind.ExternalCode, key)
			}
			cc, ok := byISO3[dims.Series[countryPos].Values[idx].ID]
			if !ok {
				continue
			}
			for obsKey, vals := range series.Observations {
				pi, err := strconv.Atoi(obsKey)
				if err != nil || pi >= len(periods) {
					return res, fmt.Errorf("imf %s: bad observation key %q", ind.ExternalCode, obsKey)
				}
				period := periods[pi].Value
				year, _ := strconv.Atoi(period)
				var v *string
				if len(vals) > 0 && vals[0] != "" && vals[0] != "NaN" {
					v = strPtr(vals[0])
				}
				res.Observations = append(res.Observations, Observation{
					IndicatorID: ind.ID, CountryCode: cc, Period: period, Value: v,
					IsProjection: year >= currentYear, SourceURL: source,
				})
			}
		}
	}
	return res, nil
}
