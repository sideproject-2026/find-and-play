package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sideproject-2026/find-and-play/apps/api/internal/db"
	"github.com/sideproject-2026/find-and-play/apps/api/internal/seed"
	"github.com/sideproject-2026/find-and-play/apps/api/internal/venues"
)

func newAPI(t *testing.T) http.Handler {
	t.Helper()
	return routes(testDB(t), nil, "")
}

// testDB needs a throwaway database: it wipes every venue and player, then loads
// the sample venues.
func testDB(t *testing.T) *sql.DB {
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
	if _, err := pool.Exec(`DELETE FROM bookings; DELETE FROM venues; DELETE FROM players`); err != nil {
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
	return pool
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

// AC-06 and AC-20: today to 14 days ahead, and blocked hours are unavailable.
func TestAvailability(t *testing.T) {
	api := newAPI(t)
	const path = "/v1/venues/sample-makati-night-courts/availability"
	var a venues.Availability
	get(t, api, path, http.StatusOK, &a)
	first, err := time.Parse("2006-01-02", a.FirstDate)
	if err != nil {
		t.Fatal(err)
	}
	day := func(n int) string { return first.AddDate(0, 0, n).Format("2006-01-02") }
	if a.Date != day(0) || a.LastDate != day(14) {
		t.Errorf("date %s, range %s to %s", a.Date, a.FirstDate, a.LastDate)
	}

	pool, err := db.Open(t.Context(), os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := pool.Exec(`INSERT INTO venue_closures (venue_id, court_id, date, start_hour, end_hour, reason)
		SELECT v.id, c.id, $1, 8, 12, 'Private event' FROM venues v JOIN courts c ON c.venue_id = v.id
		WHERE v.slug = 'sample-makati-night-courts' AND c.name = 'Court 2'`, day(2)); err != nil {
		t.Fatal(err)
	}
	get(t, api, path+"?date="+day(2), http.StatusOK, &a)
	// Open 8 AM to 2 AM, with peak from 5 PM to midnight.
	if len(a.Hours) != 18 || len(a.Courts) != 3 || a.Hours[17].Hour != 25 {
		t.Fatalf("hours %v, courts %d", a.Hours, len(a.Courts))
	}
	for i, want := range map[int]int{8: 600, 9: 950, 15: 950, 16: 600} {
		if got := a.Hours[i].PricePHP; got == nil || *got != want {
			t.Errorf("price at %d = %v, want %d", a.Hours[i].Hour, got, want)
		}
	}
	for i, status := range a.Courts[1].Slots {
		want := "free"
		if i < 4 {
			want = "unavailable"
		}
		if status != want || a.Courts[0].Slots[i] != "free" {
			t.Errorf("hour %d: court 2 %s, court 1 %s", a.Hours[i].Hour, status, a.Courts[0].Slots[i])
		}
	}

	for _, date := range []string{day(-1), day(15), "2026-02-30", "soon"} {
		get(t, api, path+"?date="+date, http.StatusBadRequest, nil)
	}
	get(t, api, "/v1/venues/sample-pasig-pending/availability", http.StatusNotFound, nil)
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
