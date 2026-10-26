package sources

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// WikimediaPageviews reads monthly human page views for a fixed set of
// business-topic articles. Views are per language edition, not per country, so
// they are stored apart from country indicators and must never be presented as
// a country signal.
type WikimediaPageviews struct{}

func (WikimediaPageviews) SourceID() string { return "wikimedia_pageviews" }

func (WikimediaPageviews) Indicators() []Indicator { return nil }

// AttentionPoint is one month of views for one article in one language edition.
type AttentionPoint struct {
	Project string
	Article string
	Period  string
	Views   int64
	URL     string
}

// AttentionTopics are the tracked articles per language edition.
var AttentionTopics = map[string][]string{
	"en.wikipedia": {"Entrepreneurship", "Startup_company", "Small_business", "Freelancer", "Remote_work", "E-commerce", "Unemployment", "Inflation", "Franchising", "Crowdfunding"},
	"ar.wikipedia": {"ريادة_الأعمال", "شركة_ناشئة", "مشروع_صغير", "عمل_حر", "عمل_عن_بعد", "تجارة_إلكترونية", "بطالة", "تضخم_اقتصادي", "امتياز_تجاري", "تمويل_جماعي"},
}

type wikiViews struct {
	Items []struct {
		Timestamp string `json:"timestamp"`
		Views     int64  `json:"views"`
	} `json:"items"`
}

func (WikimediaPageviews) Fetch(ctx context.Context, c *Client, _ []Market) (Result, error) {
	var res Result
	now := time.Now().UTC()
	// Whole months only: stop at the end of last month, start 24 months back.
	end := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, -1)
	start := time.Date(end.Year()-2, end.Month(), 1, 0, 0, 0, 0, time.UTC)
	for _, project := range []string{"en.wikipedia", "ar.wikipedia"} {
		for _, article := range AttentionTopics[project] {
			endpoint := fmt.Sprintf("https://wikimedia.org/api/rest_v1/metrics/pageviews/per-article/%s/all-access/user/%s/monthly/%s/%s",
				project, url.PathEscape(article), start.Format("20060102"), end.Format("20060102"))
			var v wikiViews
			if err := c.GetJSON(ctx, endpoint, &v); err != nil {
				// 404 means Wikimedia has no views recorded for the article.
				if strings.Contains(err.Error(), "returned 404") {
					continue
				}
				return res, fmt.Errorf("wikimedia %s/%s: %w", project, article, err)
			}
			for _, it := range v.Items {
				if len(it.Timestamp) < 6 {
					continue
				}
				res.Attention = append(res.Attention, AttentionPoint{
					Project: project, Article: article, Period: it.Timestamp[:4] + "-" + it.Timestamp[4:6], Views: it.Views,
					URL: fmt.Sprintf("https://%s.org/wiki/%s", project, url.PathEscape(article)),
				})
			}
			// Stay far below the documented 200 requests per minute.
			select {
			case <-ctx.Done():
				return res, ctx.Err()
			case <-time.After(400 * time.Millisecond):
			}
		}
	}
	return res, nil
}
