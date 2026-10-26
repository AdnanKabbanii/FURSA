package httpapi

import "net/http"

type attentionPoint struct {
	Period string `json:"period"`
	Views  int64  `json:"views"`
}

type attentionSeries struct {
	Project string           `json:"project"`
	Article string           `json:"article"`
	URL     string           `json:"source_url"`
	Series  []attentionPoint `json:"series"`
}

// languageAttention serves monthly Wikipedia views per language edition. They
// describe interest among readers of a language, not a country, and are not
// demand; the response says so.
func (s *Server) languageAttention(w http.ResponseWriter, r *http.Request) {
	rows, err := s.Pool.Query(r.Context(), `
		select a.project, a.article, a.source_url, a.period, a.views
		from language_attention a
		join source_permissions sp on sp.id = a.source_id
		where `+publicSourceFilter+`
		order by a.project, a.article, a.period`)
	if err != nil {
		internalError(w, r, err)
		return
	}
	defer rows.Close()
	var out []*attentionSeries
	idx := map[string]*attentionSeries{}
	for rows.Next() {
		var project, article, url, period string
		var views int64
		if err := rows.Scan(&project, &article, &url, &period, &views); err != nil {
			internalError(w, r, err)
			return
		}
		key := project + "/" + article
		cur, ok := idx[key]
		if !ok {
			cur = &attentionSeries{Project: project, Article: article, URL: url}
			idx[key] = cur
			out = append(out, cur)
		}
		cur.Series = append(cur.Series, attentionPoint{Period: period, Views: views})
	}
	if err := rows.Err(); err != nil {
		internalError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=300")
	writeJSON(w, http.StatusOK, map[string]any{
		"data_kind": "language_attention",
		"scope":     "language_edition",
		"caveat_en": "Page views by Wikipedia language edition. They describe reader interest in a language, not in a country, and are not demand for any product.",
		"caveat_ar": "مشاهدات الصفحات حسب إصدار ويكيبيديا اللغوي. تصف اهتمام قرّاء لغة ما وليس بلداً بعينه، وليست طلباً على أي منتج.",
		"license":   "CC0 1.0",
		"articles":  out,
	})
}
