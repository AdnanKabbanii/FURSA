package sources

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

// UNESCOUIS fetches education indicators from the UNESCO Institute for
// Statistics public data API.
type UNESCOUIS struct{}

func (UNESCOUIS) SourceID() string { return "unesco_uis" }

const uisCaveatEN = "UNESCO Institute for Statistics figure. Reporting years differ by country and some countries do not report every year."
const uisCaveatAR = "رقم من معهد اليونسكو للإحصاء. تختلف سنوات الإبلاغ بين البلدان وقد لا يبلّغ بعضها كل سنة."

func (UNESCOUIS) Indicators() []Indicator {
	ind := func(code, en, ar string) Indicator {
		return Indicator{
			ID: "unesco_uis:" + code, SourceID: "unesco_uis", ExternalCode: code,
			LabelEN: en, LabelAR: ar, Unit: "percent", Category: "education", SignalClass: "context",
			CaveatEN: uisCaveatEN, CaveatAR: uisCaveatAR, MaxAgeYears: 3,
		}
	}
	return []Indicator{
		ind("XGDP.FSGOV", "Government expenditure on education (% of GDP)", "الإنفاق الحكومي على التعليم (٪ من الناتج المحلي)"),
		ind("LR.AG15T99", "Adult literacy rate, age 15+ (%)", "معدل معرفة القراءة والكتابة لدى البالغين، الأعمار ١٥ فأكثر (٪)"),
		ind("GER.2T3", "Gross enrolment ratio, secondary education (%)", "نسبة الالتحاق الإجمالية بالتعليم الثانوي (٪)"),
	}
}

type uisResponse struct {
	Records []struct {
		Indicator string   `json:"indicatorId"`
		GeoUnit   string   `json:"geoUnit"`
		Year      int      `json:"year"`
		Value     *float64 `json:"value"`
	} `json:"records"`
}

// Fetch asks for one indicator and country at a time: the API returns nothing
// when several geoUnit parameters are combined.
func (u UNESCOUIS) Fetch(ctx context.Context, c *Client, markets []Market) (Result, error) {
	var res Result
	minYear := time.Now().UTC().Year() - 15
	for _, ind := range u.Indicators() {
		for _, m := range markets {
			endpoint := fmt.Sprintf("https://api.uis.unesco.org/api/public/data/indicators?indicator=%s&geoUnit=%s&start=%d",
				url.QueryEscape(ind.ExternalCode), url.QueryEscape(m.ISO3), minYear)
			var r uisResponse
			if err := c.GetJSON(ctx, endpoint, &r); err != nil {
				return res, err
			}
			for _, rec := range r.Records {
				if rec.Indicator != ind.ExternalCode || rec.GeoUnit != m.ISO3 || rec.Year < minYear {
					continue
				}
				var v *string
				if rec.Value != nil {
					v = strPtr(strconv.FormatFloat(*rec.Value, 'f', -1, 64))
				}
				res.Observations = append(res.Observations, Observation{
					IndicatorID: ind.ID, CountryCode: m.CountryCode, Period: strconv.Itoa(rec.Year), Value: v,
					SourceURL: "https://databrowser.uis.unesco.org/",
				})
			}
		}
	}
	return res, nil
}
