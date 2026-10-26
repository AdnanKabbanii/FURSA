package sources

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// WorldBank fetches World Development Indicators.
// API docs: https://datahelpdesk.worldbank.org/knowledgebase/articles/889392
type WorldBank struct{}

// wbMaxAge allows 3-year-old figures for structural series that move slowly
// or are surveyed every few years; prices, output, flows and labour-market
// rates keep the 2-year default.
var wbMaxAge = map[string]int{
	"SP.POP.TOTL": 3, "SP.POP.GROW": 3, "SP.POP.1564.TO.ZS": 3, "SP.URB.TOTL.IN.ZS": 3,
	"IT.NET.USER.ZS": 3, "IT.CEL.SETS.P2": 3, "IT.NET.BBND.P2": 3, "IT.NET.SECR.P6": 3,
	"NV.SRV.TOTL.ZS": 3, "SL.EMP.SELF.ZS": 3, "SL.EMP.VULN.ZS": 3, "SE.TER.ENRR": 3,
	"FX.OWN.TOTL.ZS": 3, "GB.XPD.RSDV.GD.ZS": 3,
}

const wbCaveatEN = "Official statistic from the World Bank. Describes the economy, not demand for any product."
const wbCaveatAR = "إحصاء رسمي من البنك الدولي. يصف الاقتصاد ولا يدل على الطلب على أي منتج."

func (WorldBank) SourceID() string { return "worldbank_wdi" }

func (WorldBank) Indicators() []Indicator {
	ind := func(code, en, ar, unit, category string) Indicator {
		return Indicator{
			ID: "worldbank_wdi:" + code, SourceID: "worldbank_wdi", ExternalCode: code,
			LabelEN: en, LabelAR: ar, Unit: unit, Category: category, SignalClass: "context",
			CaveatEN: wbCaveatEN, CaveatAR: wbCaveatAR, MaxAgeYears: wbMaxAge[code],
		}
	}
	return []Indicator{
		ind("SP.POP.TOTL", "Population", "عدد السكان", "people", "economy"),
		ind("NY.GDP.MKTP.CD", "GDP (current US$)", "الناتج المحلي الإجمالي (بالدولار الأمريكي الجاري)", "usd", "economy"),
		ind("NY.GDP.PCAP.CD", "GDP per capita (current US$)", "نصيب الفرد من الناتج المحلي الإجمالي (بالدولار الجاري)", "usd", "economy"),
		ind("FP.CPI.TOTL.ZG", "Inflation, consumer prices (annual %)", "التضخم، أسعار المستهلك (٪ سنوياً)", "percent", "economy"),
		ind("BX.TRF.PWKR.DT.GD.ZS", "Personal remittances received (% of GDP)", "التحويلات الشخصية الواردة (٪ من الناتج المحلي)", "percent", "economy"),
		ind("IT.NET.USER.ZS", "Individuals using the internet (% of population)", "الأفراد الذين يستخدمون الإنترنت (٪ من السكان)", "percent", "digital"),
		ind("IT.CEL.SETS.P2", "Mobile cellular subscriptions (per 100 people)", "اشتراكات الهاتف المحمول (لكل ١٠٠ شخص)", "per_100_people", "digital"),
		ind("SL.UEM.TOTL.ZS", "Unemployment, total (% of labour force, modelled ILO estimate)", "البطالة، الإجمالي (٪ من القوى العاملة، تقدير منظمة العمل الدولية)", "percent", "labour"),

		ind("SP.URB.TOTL.IN.ZS", "Urban population (% of total population)", "سكان الحضر (٪ من إجمالي السكان)", "percent", "demography"),
		ind("SP.POP.1564.TO.ZS", "Population ages 15-64 (% of total population)", "السكان في الفئة العمرية ١٥-٦٤ (٪ من إجمالي السكان)", "percent", "demography"),
		ind("SP.POP.GROW", "Population growth (annual %)", "نمو السكان (٪ سنوياً)", "percent", "demography"),

		ind("NE.CON.PRVT.PC.KD", "Household consumption per capita (constant 2015 US$)", "إنفاق الأسر للفرد (بالدولار الثابت لعام ٢٠١٥)", "usd", "economy"),
		ind("NV.SRV.TOTL.ZS", "Services, value added (% of GDP)", "قطاع الخدمات، القيمة المضافة (٪ من الناتج المحلي)", "percent", "economy"),
		ind("BX.KLT.DINV.WD.GD.ZS", "Foreign direct investment, net inflows (% of GDP)", "الاستثمار الأجنبي المباشر، صافي التدفقات الواردة (٪ من الناتج المحلي)", "percent", "economy"),
		ind("NE.EXP.GNFS.ZS", "Exports of goods and services (% of GDP)", "صادرات السلع والخدمات (٪ من الناتج المحلي)", "percent", "trade"),
		ind("ST.INT.ARVL", "International tourism, number of arrivals", "السياحة الدولية، عدد الوافدين", "people", "trade"),

		ind("IT.NET.BBND.P2", "Fixed broadband subscriptions (per 100 people)", "اشتراكات النطاق العريض الثابت (لكل ١٠٠ شخص)", "per_100_people", "digital"),
		ind("IT.NET.SECR.P6", "Secure internet servers (per 1 million people)", "خوادم الإنترنت الآمنة (لكل مليون شخص)", "count", "digital"),

		ind("SL.TLF.CACT.ZS", "Labour force participation rate (% of population 15+, modelled ILO estimate)", "معدل المشاركة في القوى العاملة (٪ من السكان ١٥+، تقدير منظمة العمل الدولية)", "percent", "labour"),
		ind("SL.TLF.TOTL.IN", "Labour force, total", "القوى العاملة، الإجمالي", "people", "labour"),
		ind("SL.EMP.SELF.ZS", "Self-employed (% of total employment, modelled ILO estimate)", "العاملون لحسابهم الخاص (٪ من إجمالي التوظيف، تقدير منظمة العمل الدولية)", "percent", "labour"),
		ind("SL.EMP.VULN.ZS", "Vulnerable employment (% of total employment, modelled ILO estimate)", "العمالة الهشة (٪ من إجمالي التوظيف، تقدير منظمة العمل الدولية)", "percent", "labour"),

		ind("SE.TER.ENRR", "School enrolment, tertiary (% gross)", "الالتحاق بالتعليم العالي (٪ إجمالي)", "percent", "education"),

		ind("IC.BUS.NDNS.ZS", "New business density (new registrations per 1,000 people ages 15-64)", "كثافة الأعمال الجديدة (تسجيلات جديدة لكل ١٠٠٠ شخص بعمر ١٥-٦٤)", "count", "business"),
		ind("FX.OWN.TOTL.ZS", "Account ownership at a financial institution or mobile-money service (% of ages 15+)", "ملكية حساب لدى مؤسسة مالية أو خدمة أموال عبر الهاتف (٪ من السكان ١٥+)", "percent", "business"),
		ind("FS.AST.PRVT.GD.ZS", "Domestic credit to private sector by banks (% of GDP)", "الائتمان المحلي المقدم من البنوك للقطاع الخاص (٪ من الناتج المحلي)", "percent", "business"),
		ind("GB.XPD.RSDV.GD.ZS", "Research and development expenditure (% of GDP)", "الإنفاق على البحث والتطوير (٪ من الناتج المحلي)", "percent", "business"),
	}
}

type wbMeta struct {
	Pages       int    `json:"pages"`
	LastUpdated string `json:"lastupdated"`
}

type wbRow struct {
	Country struct {
		ID string `json:"id"`
	} `json:"country"`
	Date  string       `json:"date"`
	Value *json.Number `json:"value"`
}

func (w WorldBank) Fetch(ctx context.Context, c *Client, markets []Market) (Result, error) {
	codes := make([]string, len(markets))
	for i, m := range markets {
		codes[i] = m.CountryCode
	}
	end := time.Now().UTC().Year()
	res := Result{Indicators: []Indicator{}}
	for _, ind := range w.Indicators() {
		license, upstream, err := wbSeriesLicense(ctx, c, ind.ExternalCode)
		if err != nil {
			return res, err
		}
		// Some WDI series are third-party data that may not be redistributed.
		// Only collect series the World Bank publishes under CC BY 4.0.
		if license != "CC BY-4.0" {
			continue
		}
		ind.License, ind.Upstream = license, upstream
		res.Indicators = append(res.Indicators, ind)

		u := fmt.Sprintf("https://api.worldbank.org/v2/country/%s/indicator/%s?format=json&per_page=500&date=%d:%d",
			strings.Join(codes, ";"), url.PathEscape(ind.ExternalCode), end-15, end)
		var raw []json.RawMessage
		if err := c.GetJSON(ctx, u, &raw); err != nil {
			return res, err
		}
		if len(raw) < 2 {
			return res, fmt.Errorf("world bank %s: unexpected response shape", ind.ExternalCode)
		}
		var meta wbMeta
		var rows []wbRow
		if err := json.Unmarshal(raw[0], &meta); err != nil {
			return res, err
		}
		if err := json.Unmarshal(raw[1], &rows); err != nil {
			return res, err
		}
		if meta.Pages > 1 {
			return res, fmt.Errorf("world bank %s: %d pages, pagination not implemented", ind.ExternalCode, meta.Pages)
		}
		var updated *time.Time
		if t, err := time.Parse("2006-01-02", meta.LastUpdated); err == nil {
			updated = &t
		}
		source := fmt.Sprintf("https://data.worldbank.org/indicator/%s", ind.ExternalCode)
		for _, r := range rows {
			var v *string
			if r.Value != nil {
				v = strPtr(r.Value.String())
			}
			res.Observations = append(res.Observations, Observation{
				IndicatorID: ind.ID, CountryCode: r.Country.ID, Period: r.Date, Value: v,
				SourceURL: source, ProviderUpdated: updated,
			})
		}
	}
	return res, nil
}

type wbMetadata struct {
	Source []struct {
		Concept []struct {
			Variable []struct {
				Metatype []struct {
					ID    string `json:"id"`
					Value string `json:"value"`
				} `json:"metatype"`
			} `json:"variable"`
		} `json:"concept"`
	} `json:"source"`
}

// wbSeriesLicense reads the licence and original producer from WDI series metadata.
func wbSeriesLicense(ctx context.Context, c *Client, code string) (license, upstream string, err error) {
	u := fmt.Sprintf("https://api.worldbank.org/v2/sources/2/series/%s/metadata?format=json", url.PathEscape(code))
	var md wbMetadata
	if err := c.GetJSON(ctx, u, &md); err != nil {
		return "", "", err
	}
	if len(md.Source) == 0 || len(md.Source[0].Concept) == 0 || len(md.Source[0].Concept[0].Variable) == 0 {
		return "", "", fmt.Errorf("world bank %s: metadata missing", code)
	}
	for _, mt := range md.Source[0].Concept[0].Variable[0].Metatype {
		switch mt.ID {
		case "License_Type":
			license = strings.TrimSpace(mt.Value)
		case "Source":
			upstream = strings.TrimSpace(mt.Value)
		}
	}
	return license, upstream, nil
}
