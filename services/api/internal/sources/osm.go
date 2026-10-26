package sources

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// OSMOverpass counts mapped points of interest per country. OpenStreetMap is
// volunteer-mapped and uneven; counts are a lower bound, not a business census.
type OSMOverpass struct{}

func (OSMOverpass) SourceID() string { return "osm_overpass" }

func (OSMOverpass) Indicators() []Indicator { return nil }

// POICategories are the counted categories. Filters use Overpass QL syntax.
var POICategories = []struct {
	Key    string
	Filter string
}{
	{"cafe", `nwr["amenity"="cafe"]`},
	{"restaurant", `nwr["amenity"="restaurant"]`},
	{"bakery", `nwr["shop"="bakery"]`},
	{"pharmacy", `nwr["amenity"="pharmacy"]`},
	{"dentist", `nwr["amenity"="dentist"]`},
	{"beauty_salon", `nwr["shop"~"^(beauty|hairdresser)$"]`},
	{"fitness_centre", `nwr["leisure"="fitness_centre"]`},
	{"supermarket", `nwr["shop"~"^(supermarket|convenience)$"]`},
	{"clothes_shop", `nwr["shop"="clothes"]`},
	{"mobile_phone_shop", `nwr["shop"="mobile_phone"]`},
	{"car_repair", `nwr["shop"="car_repair"]`},
	{"coworking", `nwr["amenity"="coworking_space"]`},
	{"clinic", `nwr["amenity"="clinic"]`},
	{"hotel", `nwr["tourism"~"^(hotel|guest_house|hostel)$"]`},
	{"bank", `nwr["amenity"="bank"]`},
	{"laundry", `nwr["shop"~"^(laundry|dry_cleaning)$"]`},
	{"car_wash", `nwr["amenity"="car_wash"]`},
	{"language_school", `nwr["amenity"~"^(language_school|prep_school)$"]`},
	{"kindergarten", `nwr["amenity"="kindergarten"]`},
	{"events_venue", `nwr["amenity"~"^(events_venue|conference_centre)$"]`},
	{"printing_shop", `nwr["shop"~"^(copyshop|stationery)$"]`},
	{"electronics_shop", `nwr["shop"~"^(electronics|computer)$"]`},
	{"electronics_repair", `nwr["craft"="electronics_repair"]`},
	{"florist_gift", `nwr["shop"~"^(florist|gift)$"]`},
	{"furniture_shop", `nwr["shop"~"^(furniture|interior_decoration)$"]`},
	{"optician", `nwr["shop"="optician"]`},
	{"veterinary", `nwr["amenity"="veterinary"]`},
	{"pet_shop", `nwr["shop"="pet"]`},
	{"tailor", `nwr["shop"="tailor"]`},
	{"estate_agent", `nwr["office"="estate_agent"]`},
	{"travel_agency", `nwr["shop"="travel_agency"]`},
	{"photographer", `nwr["craft"="photographer"]`},
	{"business_with_website", `nwr["shop"]["website"]`},
}

// overpassChunk bounds the statements per request so a large country (Saudi
// Arabia) stays within the public instance's per-query timeout.
const overpassChunk = 4

type overpassResponse struct {
	OSM3S struct {
		TimestampOSMBase string `json:"timestamp_osm_base"`
	} `json:"osm3s"`
	Elements []struct {
		Type string            `json:"type"`
		Tags map[string]string `json:"tags"`
	} `json:"elements"`
}

const overpassEndpoint = "https://overpass-api.de/api/interpreter"

func (OSMOverpass) Fetch(ctx context.Context, c *Client, markets []Market) (Result, error) {
	var res Result
	for _, m := range markets {
		// All chunks of one country share the first chunk's snapshot time so the
		// API, which reads the newest snapshot per country, sees every category.
		var snapshot time.Time
		for from := 0; from < len(POICategories); from += overpassChunk {
			cats := POICategories[from:min(from+overpassChunk, len(POICategories))]
			// Each statement emits one count element, in order.
			var q strings.Builder
			fmt.Fprintf(&q, `[out:json][timeout:170];area["ISO3166-1"="%s"][admin_level=2]->.a;`, m.CountryCode)
			for _, cat := range cats {
				fmt.Fprintf(&q, `%s(area.a);out count;`, cat.Filter)
			}
			query := q.String()
			var body []byte
			var err error
			// The public instance answers 502/504 when busy; a counted query can
			// take close to a minute. Retry patiently before giving up.
			for attempt := 0; attempt < 4; attempt++ {
				if attempt > 0 {
					select {
					case <-ctx.Done():
						return res, ctx.Err()
					case <-time.After(30 * time.Second):
					}
				}
				body, err = c.Do(ctx, func(ctx context.Context) (*http.Request, error) {
					req, err := http.NewRequestWithContext(ctx, http.MethodPost, overpassEndpoint,
						strings.NewReader(url.Values{"data": {query}}.Encode()))
					if err == nil {
						req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
						req.Header.Set("Accept", "application/json")
					}
					return req, err
				})
				if err == nil || !errors.Is(err, errRetryable) {
					break
				}
			}
			if err != nil {
				return res, fmt.Errorf("overpass %s: %w", m.CountryCode, err)
			}
			var r overpassResponse
			if err := json.Unmarshal(body, &r); err != nil {
				return res, fmt.Errorf("overpass %s: decode: %w", m.CountryCode, err)
			}
			if snapshot.IsZero() {
				if snapshot, err = time.Parse(time.RFC3339, r.OSM3S.TimestampOSMBase); err != nil {
					return res, fmt.Errorf("overpass %s: missing snapshot timestamp", m.CountryCode)
				}
			}
			if len(r.Elements) != len(cats) {
				return res, fmt.Errorf("overpass %s: expected %d counts, got %d", m.CountryCode, len(cats), len(r.Elements))
			}
			for i, el := range r.Elements {
				n, err := strconv.Atoi(el.Tags["total"])
				if el.Type != "count" || err != nil {
					return res, fmt.Errorf("overpass %s: element %d is not a count", m.CountryCode, from+i)
				}
				res.POICounts = append(res.POICounts, POICount{
					CountryCode: m.CountryCode, Category: cats[i].Key,
					OSMFilter: cats[i].Filter, Count: n, SnapshotAt: snapshot,
				})
			}
			// Be polite to the shared public instance between heavy area queries.
			select {
			case <-ctx.Done():
				return res, ctx.Err()
			case <-time.After(5 * time.Second):
			}
		}
	}
	return res, nil
}
