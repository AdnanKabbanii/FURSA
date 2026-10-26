package sources

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"
)

// GDELT counts news articles per month that mention a topic, restricted to
// outlets based in each market (sourcecountry). It stores counts only: linked
// articles belong to their publishers. Counts move with GDELT's own monitoring
// coverage, so they are a rough attention signal, never demand.
type GDELT struct{}

func (GDELT) SourceID() string { return "gdelt_doc" }

const gdeltCaveatEN = "Count of news articles in GDELT from outlets based in this country. GDELT's coverage changes over time, so trends are indicative only. Media attention is not customer demand."
const gdeltCaveatAR = "عدد المقالات الإخبارية في GDELT من وسائل إعلام مقرها في هذا البلد. تتغير تغطية GDELT بمرور الوقت، فالاتجاهات إرشادية فقط. الاهتمام الإعلامي ليس طلباً من العملاء."

// gdeltTopics are the tracked topics. Queries are English: GDELT matches them
// against its machine translation of non-English coverage.
var gdeltTopics = []struct {
	Key, Query, EN, AR string
}{
	{"startups", `(startup OR entrepreneurship OR "small business")`,
		"News articles mentioning startups or small business (per month)", "مقالات إخبارية تذكر الشركات الناشئة أو الأعمال الصغيرة (شهرياً)"},
	{"unemployment", `(unemployment OR layoffs OR "job losses")`,
		"News articles mentioning unemployment or layoffs (per month)", "مقالات إخبارية تذكر البطالة أو تسريح العاملين (شهرياً)"},
	{"inflation", `(inflation OR "rising prices" OR "cost of living")`,
		"News articles mentioning inflation or cost of living (per month)", "مقالات إخبارية تذكر التضخم أو تكلفة المعيشة (شهرياً)"},
	{"ecommerce", `("e-commerce" OR "online shopping" OR fintech)`,
		"News articles mentioning e-commerce or fintech (per month)", "مقالات إخبارية تذكر التجارة الإلكترونية أو التقنية المالية (شهرياً)"},
	{"remote_work", `("remote work" OR freelance OR "digital nomad")`,
		"News articles mentioning remote work or freelancing (per month)", "مقالات إخبارية تذكر العمل عن بُعد أو العمل الحر (شهرياً)"},
}

func (GDELT) Indicators() []Indicator {
	out := make([]Indicator, len(gdeltTopics))
	for i, t := range gdeltTopics {
		out[i] = Indicator{
			ID: "gdelt_doc:" + t.Key, SourceID: "gdelt_doc", ExternalCode: t.Key,
			LabelEN: t.EN, LabelAR: t.AR, Unit: "count", Category: "media", SignalClass: "context",
			CaveatEN: gdeltCaveatEN, CaveatAR: gdeltCaveatAR,
		}
	}
	return out
}

type gdeltTimeline struct {
	Timeline []struct {
		Series string `json:"series"`
		Data   []struct {
			Date  string  `json:"date"`
			Value float64 `json:"value"`
		} `json:"data"`
	} `json:"timeline"`
}

// gdeltRequestGap keeps well above the documented one request per 5 seconds.
const gdeltRequestGap = 8 * time.Second

func (g GDELT) Fetch(ctx context.Context, c *Client, markets []Market) (Result, error) {
	var res Result
	now := time.Now().UTC()
	currentMonth := now.Format("2006-01")
	for _, t := range gdeltTopics {
		for _, m := range markets {
			if m.FIPS == "" {
				return res, fmt.Errorf("gdelt: market %s has no FIPS code", m.CountryCode)
			}
			q := fmt.Sprintf("%s sourcecountry:%s", t.Query, m.FIPS)
			endpoint := "https://api.gdeltproject.org/api/v2/doc/doc?mode=timelinevolraw&format=json&timespan=12months&query=" + url.QueryEscape(q)
			var tl gdeltTimeline
			var err error
			// A 429 from GDELT means we were too quick, and its edge often drops
			// connections under load: wait longer and try again.
			for attempt := 0; attempt < 4; attempt++ {
				if err = c.GetJSON(ctx, endpoint, &tl); err == nil {
					break
				}
				if strings.Contains(err.Error(), "decode") {
					break
				}
				select {
				case <-ctx.Done():
					return res, ctx.Err()
				case <-time.After(45 * time.Second):
				}
			}
			if err != nil {
				return res, fmt.Errorf("gdelt %s/%s: %w", t.Key, m.CountryCode, err)
			}
			for _, o := range monthlyTotals(tl, currentMonth) {
				res.Observations = append(res.Observations, Observation{
					IndicatorID: "gdelt_doc:" + t.Key, CountryCode: m.CountryCode, Period: o.period, Value: strPtr(o.value),
					SourceURL: "https://www.gdeltproject.org/",
				})
			}
			select {
			case <-ctx.Done():
				return res, ctx.Err()
			case <-time.After(gdeltRequestGap):
			}
		}
	}
	// Every topic and country coming back empty means the request or the
	// response shape is wrong, or GDELT is throttling us. Fail rather than
	// report success and replace earlier observations with nothing.
	if len(res.Observations) == 0 {
		return res, fmt.Errorf("gdelt: no data returned for any topic or country")
	}
	return res, nil
}

type monthTotal struct{ period, value string }

// monthlyTotals sums the timeline's daily article counts per calendar month and
// drops the current, still-incomplete month.
func monthlyTotals(tl gdeltTimeline, currentMonth string) []monthTotal {
	sums := map[string]float64{}
	for _, s := range tl.Timeline {
		for _, d := range s.Data {
			// Dates look like 20260115T000000Z.
			if len(d.Date) < 6 {
				continue
			}
			month := d.Date[:4] + "-" + d.Date[4:6]
			if month == currentMonth {
				continue
			}
			sums[month] += d.Value
		}
	}
	months := make([]string, 0, len(sums))
	for k := range sums {
		months = append(months, k)
	}
	sort.Strings(months)
	out := make([]monthTotal, 0, len(months))
	for _, k := range months {
		b, _ := json.Marshal(int64(sums[k] + 0.5))
		out = append(out, monthTotal{period: k, value: string(b)})
	}
	return out
}
