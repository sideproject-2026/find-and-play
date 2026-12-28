package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/sideproject-2026/find-and-play/apps/api/internal/db"
	"github.com/sideproject-2026/find-and-play/apps/api/internal/seed"
	"github.com/sideproject-2026/find-and-play/apps/api/internal/venues"
)

// newAPI needs a throwaway database: it wipes every venue before seeding.
func newAPI(t *testing.T) http.Handler {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	pool, err := db.Open(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close() })
	var name string
	if err := pool.QueryRow(`SELECT current_database()`).Scan(&name); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(name, "_test") {
		t.Fatalf("refusing to wipe %q: the test database name must end in _test", name)
	}
	if _, err := db.Migrate(t.Context(), pool); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(`DELETE FROM venues`); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open("../../../../data/venues.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := seed.Load(t.Context(), pool, f); err != nil {
		t.Fatal(err)
	}
	return routes(pool)
}

func get(t *testing.T, h http.Handler, path string, wantStatus int, into any) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	if rec.Code != wantStatus {
		t.Fatalf("GET %s = %d, want %d: %s", path, rec.Code, wantStatus, rec.Body)
	}
	if into != nil {
		if err := json.Unmarshal(rec.Body.Bytes(), into); err != nil {
			t.Fatal(err)
		}
	}
}

// AC-01: the seed has 3 approved venues and 1 pending venue in Pasig.
func TestSearchListsOnlyApprovedVenues(t *testing.T) {
	api := newAPI(t)
	for _, path := range []string{"/v1/venues?city=pasig", "/v1/venues?q=Pasig"} {
		var res venues.SearchResult
		get(t, api, path, http.StatusOK, &res)
		if res.Total != 3 || len(res.Items) != 3 {
			t.Errorf("%s: total %d, items %d, want 3", path, res.Total, len(res.Items))
		}
	}
	get(t, api, "/v1/venues/sample-pasig-pending", http.StatusNotFound, nil)
}

// AC-02, and "%" must be searched for as text rather than match everything.
func TestSearchWithoutMatchIsEmptyList(t *testing.T) {
	api := newAPI(t)
	for _, path := range []string{"/v1/venues?q=nowhere", "/v1/venues?q=%25"} {
		rec := httptest.NewRecorder()
		api.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if !strings.Contains(rec.Body.String(), `"items":[]`) {
			t.Errorf("%s: %s", path, rec.Body)
		}
	}
}

func TestPagingCoversEveryVenueOnce(t *testing.T) {
	api := newAPI(t)
	seen := map[string]bool{}
	for _, page := range []string{"1", "2", "3", "4"} {
		var res venues.SearchResult
		get(t, api, "/v1/venues?pageSize=3&page="+page, http.StatusOK, &res)
		for _, v := range res.Items {
			if seen[v.Slug] {
				t.Errorf("%s appears twice", v.Slug)
			}
			seen[v.Slug] = true
		}
	}
	if len(seen) != 10 {
		t.Errorf("saw %d venues, want 10", len(seen))
	}
}

// AC-03: a venue with both kinds of court matches either setting.
func TestSearchFilters(t *testing.T) {
	api := newAPI(t)
	for query, want := range map[string][]string{
		"city=pasig&setting=indoor":  {"sample-pasig-indoor", "sample-pasig-hub"},
		"city=pasig&setting=outdoor": {"sample-pasig-hub", "sample-pasig-riverside"},
		// The cheapest rate counts, and the limit itself is included.
		"city=pasig&maxPrice=350":                {"sample-pasig-riverside"},
		"city=pasig&maxPrice=349":                {},
		"city=pasig&setting=indoor&maxPrice=450": {"sample-pasig-hub"},
	} {
		var res venues.SearchResult
		get(t, api, "/v1/venues?"+query, http.StatusOK, &res)
		got := []string{}
		for _, v := range res.Items {
			got = append(got, v.Slug)
		}
		if !slices.Equal(got, want) || res.Total != len(want) {
			t.Errorf("%s: got %v (total %d), want %v", query, got, res.Total, want)
		}
	}
}

// The seed gives every approved venue one credited photo.
func TestVenuesHavePhotos(t *testing.T) {
	api := newAPI(t)
	var res venues.SearchResult
	get(t, api, "/v1/venues", http.StatusOK, &res)
	for _, v := range res.Items {
		if v.CoverPhoto == nil || v.CoverPhoto.Key == "" || v.CoverPhoto.Credit == "" {
			t.Errorf("%s: cover photo %+v", v.Slug, v.CoverPhoto)
			continue
		}
		if _, err := os.Stat("../../../web/public/photos/" + v.CoverPhoto.Key); err != nil {
			t.Error(err)
		}
	}
	var p venues.Profile
	get(t, api, "/v1/venues/sample-pasig-hub", http.StatusOK, &p)
	if len(p.Photos) != 1 || p.Photos[0].Width == 0 {
		t.Errorf("photos = %+v", p.Photos)
	}
}

func TestSortByCourtsPutsLargestFirst(t *testing.T) {
	api := newAPI(t)
	var res venues.SearchResult
	get(t, api, "/v1/venues?sort=courts", http.StatusOK, &res)
	if len(res.Items) != 10 || res.Items[0].Slug != "sample-quezon-city-club" {
		t.Fatalf("got %d venues, first %+v", len(res.Items), res.Items[0])
	}
	for i := 1; i < len(res.Items); i++ {
		if res.Items[i].CourtsCount > res.Items[i-1].CourtsCount {
			t.Errorf("%s is out of order", res.Items[i].Slug)
		}
	}
}

func TestInvalidSearchIsRefused(t *testing.T) {
	api := newAPI(t)
	for _, q := range []string{"page=0", "page=x", "pageSize=51", "sort=price", "setting=roof", "maxPrice=0", "maxPrice=x", "q=%00", "q=" + strings.Repeat("a", 101)} {
		get(t, api, "/v1/venues?"+q, http.StatusBadRequest, nil)
	}
}

func TestProfileAndCities(t *testing.T) {
	api := newAPI(t)
	var p venues.Profile
	get(t, api, "/v1/venues/sample-makati-night-courts", http.StatusOK, &p)
	if len(p.Hours) != 7 || len(p.Rates) != 2 || len(p.Courts) == 0 || len(p.Amenities) == 0 {
		t.Errorf("incomplete profile: %+v", p)
	}
	if c := p.Hours[0].CloseHour; c == nil || *c != 26 {
		t.Errorf("close hour = %v, want 26 (2 AM)", c)
	}
	var cities struct{ Items []venues.City }
	get(t, api, "/v1/cities", http.StatusOK, &cities)
	if len(cities.Items) != 17 {
		t.Errorf("got %d cities, want 17", len(cities.Items))
	}
	get(t, api, "/v1/health", http.StatusOK, nil)
}
