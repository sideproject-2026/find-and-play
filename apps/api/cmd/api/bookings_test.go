package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sideproject-2026/find-and-play/apps/api/internal/bookings"
	"github.com/sideproject-2026/find-and-play/apps/api/internal/venues"
)

const bookingVenue = "sample-makati-night-courts" // 8 AM to 2 AM, peak from 5 PM to midnight

// send returns the booking, or the error code when there is one.
func send(t *testing.T, h http.Handler, method, path, token, body string) (int, string, bookings.Booking) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out struct {
		bookings.Booking
		Error struct{ Code string }
	}
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Errorf("%s %s: %v: %s", method, path, err, rec.Body)
		}
	}
	return rec.Code, out.Error.Code, out.Booking
}

func bookingDay(t *testing.T, h http.Handler, days int) (string, venues.Availability) {
	t.Helper()
	var a venues.Availability
	get(t, h, "/v1/venues/"+bookingVenue+"/availability", http.StatusOK, &a)
	first, err := time.Parse("2006-01-02", a.FirstDate)
	if err != nil {
		t.Fatal(err)
	}
	date := first.AddDate(0, 0, days).Format("2006-01-02")
	get(t, h, "/v1/venues/"+bookingVenue+"/availability?date="+date, http.StatusOK, &a)
	return date, a
}

func holdBody(courtID int64, date, hours string) string {
	return fmt.Sprintf(`{"venueSlug":%q,"courtId":%d,"date":%q,"hours":[%s]}`, bookingVenue, courtID, date, hours)
}

func slotStatus(t *testing.T, h http.Handler, days, court, hour int) string {
	t.Helper()
	_, a := bookingDay(t, h, days)
	i := slices.IndexFunc(a.Hours, func(x venues.SlotHour) bool { return x.Hour == hour })
	return a.Courts[court].Slots[i]
}

func want(t *testing.T, step string, status int, code string, wantStatus int, wantCode string) {
	t.Helper()
	if status != wantStatus || code != wantCode {
		t.Fatalf("%s = %d %q, want %d %q", step, status, code, wantStatus, wantCode)
	}
}

// AC-08, AC-09, AC-30 and the way from a hold to a confirmed booking.
func TestHoldAndConfirm(t *testing.T) {
	api, clerkAPI := newMeAPI(t)
	ana, ben := clerkAPI.token(t, "user_ana"), clerkAPI.token(t, "user_ben")
	date, a := bookingDay(t, api, 2)
	court := a.Courts[0].ID

	status, code, b := send(t, api, "POST", "/v1/bookings", ana, holdBody(court, date, "17,16"))
	want(t, "hold", status, code, 201, "")
	if b.Status != "held" || b.TotalPHP != 1550 || len(b.Slots) != 2 || b.SecondsLeft < 590 || b.SecondsLeft > 600 {
		t.Errorf("hold = %+v", b)
	}
	if got := slotStatus(t, api, 2, 0, 16); got != "unavailable" {
		t.Errorf("held slot is %s", got)
	}
	if got := slotStatus(t, api, 2, 1, 16); got != "free" {
		t.Errorf("the same hour on another court is %s", got)
	}
	status, code, _ = send(t, api, "POST", "/v1/bookings", ben, holdBody(court, date, "15,16"))
	want(t, "hold a held slot", status, code, 409, "slot_taken")
	status, code, _ = send(t, api, "POST", "/v1/bookings", ana, holdBody(court, date, "20"))
	want(t, "second hold", status, code, 409, "hold_exists")
	if status, _, held := send(t, api, "GET", "/v1/me/hold", ana, ""); status != 200 || held.Reference != b.Reference {
		t.Errorf("current hold = %d %+v", status, held)
	}

	path := "/v1/bookings/" + b.Reference
	for _, step := range []struct{ method, path string }{{"GET", path}, {"POST", path + "/confirm"}, {"POST", path + "/release"}} {
		status, code, _ = send(t, api, step.method, step.path, ben, "")
		want(t, "another player: "+step.path, status, code, 404, "booking_not_found")
	}

	status, code, _ = send(t, api, "POST", path+"/confirm", ana, "")
	want(t, "confirm without details", status, code, 409, "details_missing")
	call(t, api, http.MethodPut, ana, `{"name":"Ana Cruz","mobileNumber":"09171234567"}`, 200)

	// A new rate must not change the price of the hold (BR-10).
	if _, err := clerkAPI.db.Exec(`UPDATE rate_rules SET price_php = price_php + 100`); err != nil {
		t.Fatal(err)
	}
	for range 2 { // pressing twice confirms once
		status, code, b = send(t, api, "POST", path+"/confirm", ana, "")
		want(t, "confirm", status, code, 200, "")
		if b.Status != "confirmed" || b.TotalPHP != 1550 || b.SecondsLeft != 0 {
			t.Errorf("confirmed = %+v", b)
		}
	}
	// A confirmed booking outlives the hold time, and cannot be released.
	if _, err := clerkAPI.db.Exec(`UPDATE bookings SET hold_expires_at = now() - interval '1 hour'`); err != nil {
		t.Fatal(err)
	}
	if got := slotStatus(t, api, 2, 0, 17); got != "unavailable" {
		t.Errorf("AC-05: booked slot is %s", got)
	}
	status, code, _ = send(t, api, "POST", path+"/release", ana, "")
	want(t, "release a booking", status, code, 409, "already_confirmed")
	status, code, _ = send(t, api, "POST", "/v1/bookings", ben, holdBody(court, date, "17"))
	want(t, "hold a booked slot", status, code, 409, "slot_taken")
	status, code, _ = send(t, api, "GET", "/v1/me/hold", ana, "")
	want(t, "hold after confirming", status, code, 404, "booking_not_found")

	status, code, _ = send(t, api, "DELETE", "/v1/me", ana, "")
	want(t, "delete with an upcoming booking", status, code, 409, "upcoming_booking")
	if _, err := clerkAPI.db.Exec(`UPDATE booking_slots SET starts_at = starts_at - interval '10 days'`); err != nil {
		t.Fatal(err)
	}
	status, _, _ = send(t, api, "DELETE", "/v1/me", ana, "")
	want(t, "delete after it ended", status, "", 204, "")
	var kept int
	if err := clerkAPI.db.QueryRow(`SELECT count(*) FROM bookings WHERE player_id IS NULL`).Scan(&kept); err != nil || kept != 1 {
		t.Errorf("kept %d bookings without a player, %v", kept, err)
	}
}

// AC-10: a hold that ran out is free again and cannot be confirmed.
func TestHoldEnds(t *testing.T) {
	api, clerkAPI := newMeAPI(t)
	ana, ben := clerkAPI.token(t, "user_ana"), clerkAPI.token(t, "user_ben")
	date, a := bookingDay(t, api, 2)
	body := holdBody(a.Courts[0].ID, date, "18")
	call(t, api, http.MethodPut, ana, `{"name":"Ana Cruz","mobileNumber":"09171234567"}`, 200)

	_, _, first := send(t, api, "POST", "/v1/bookings", ana, body)
	if _, err := clerkAPI.db.Exec(`UPDATE bookings SET hold_expires_at = now()`); err != nil {
		t.Fatal(err)
	}
	if got := slotStatus(t, api, 2, 0, 18); got != "free" {
		t.Errorf("after 10 minutes the slot is %s", got)
	}
	if _, _, b := send(t, api, "GET", "/v1/bookings/"+first.Reference, ana, ""); b.Status != "expired" || b.SecondsLeft != 0 {
		t.Errorf("expired hold = %+v", b)
	}
	status, code, _ := send(t, api, "POST", "/v1/bookings/"+first.Reference+"/confirm", ana, "")
	want(t, "confirm too late", status, code, 409, "hold_ended")

	status, code, second := send(t, api, "POST", "/v1/bookings", ben, body)
	want(t, "hold the freed slot", status, code, 201, "")
	status, code, _ = send(t, api, "POST", "/v1/bookings/"+first.Reference+"/release", ana, "")
	want(t, "release an ended hold", status, code, 200, "")
	status, code, b := send(t, api, "POST", "/v1/bookings/"+second.Reference+"/release", ben, "")
	want(t, "release", status, code, 200, "")
	if got := slotStatus(t, api, 2, 0, 18); b.Status != "released" || got != "free" {
		t.Errorf("released hold = %+v, slot %s", b, got)
	}

	// Deleting the account gives up a hold.
	status, code, _ = send(t, api, "POST", "/v1/bookings", ana, body)
	want(t, "hold again", status, code, 201, "")
	status, _, _ = send(t, api, "DELETE", "/v1/me", ana, "")
	want(t, "delete while holding", status, "", 204, "")
	if got := slotStatus(t, api, 2, 0, 18); got != "free" {
		t.Errorf("after deleting the account the slot is %s", got)
	}
}

// AC-11 and BR-20: of many requests at once, exactly one wins.
func TestHoldRace(t *testing.T) {
	api, clerkAPI := newMeAPI(t)
	date, a := bookingDay(t, api, 3)
	const n = 8
	race := func(token func(i int) string, body func(i int) string) map[string]int {
		var wg sync.WaitGroup
		var mu sync.Mutex
		codes := map[string]int{}
		for i := range n {
			tok, b := token(i), body(i)
			wg.Add(1)
			go func() {
				defer wg.Done()
				_, code, _ := send(t, api, "POST", "/v1/bookings", tok, b)
				mu.Lock()
				defer mu.Unlock()
				codes[code]++
			}()
		}
		wg.Wait()
		return codes
	}
	for i := range n {
		id := fmt.Sprintf("user_%d", i)
		clerkAPI.users[id] = id + "@example.com"
	}
	got := race(func(i int) string { return clerkAPI.token(t, fmt.Sprintf("user_%d", i)) },
		func(int) string { return holdBody(a.Courts[0].ID, date, "19,20") })
	if got[""] != 1 || got["slot_taken"] != n-1 {
		t.Errorf("players racing for one slot: %v", got)
	}
	got = race(func(int) string { return clerkAPI.token(t, "user_ana") },
		func(i int) string { return holdBody(a.Courts[1].ID, date, fmt.Sprint(10+i)) })
	if got[""] != 1 || got["hold_exists"] != n-1 {
		t.Errorf("one player pressing many times: %v", got)
	}
}

// 1 AM after one evening is the same hour as 1 AM on the next date.
func TestSlotsAfterMidnightAreNotSoldTwice(t *testing.T) {
	api, clerkAPI := newMeAPI(t)
	if _, err := clerkAPI.db.Exec(`UPDATE venue_hours SET open_hour = 0;
		UPDATE rate_rules SET start_hour = 0 WHERE band = 'off_peak'`); err != nil {
		t.Fatal(err)
	}
	date, a := bookingDay(t, api, 2)
	next, _ := bookingDay(t, api, 3)
	status, code, _ := send(t, api, "POST", "/v1/bookings", clerkAPI.token(t, "user_ana"), holdBody(a.Courts[0].ID, date, "25"))
	want(t, "hold 1 AM after the evening", status, code, 201, "")
	if got := slotStatus(t, api, 3, 0, 1); got != "unavailable" {
		t.Errorf("1 AM on the next date is %s", got)
	}
	status, code, _ = send(t, api, "POST", "/v1/bookings", clerkAPI.token(t, "user_ben"), holdBody(a.Courts[0].ID, next, "1"))
	want(t, "hold it from the next date", status, code, 409, "slot_taken")
}

func TestHoldRefusesBadRequests(t *testing.T) {
	api, clerkAPI := newMeAPI(t)
	ana := clerkAPI.token(t, "user_ana")
	date, a := bookingDay(t, api, 2)
	court := a.Courts[0].ID
	late, _ := time.Parse("2006-01-02", a.LastDate)
	for body, code := range map[string]string{
		``:                                     "invalid_request",
		holdBody(court, date, ""):              "no_slots",
		holdBody(court, "", "17"):              "invalid_request",
		holdBody(court, date, "7"):             "slot_not_offered",
		holdBody(court, date, "26"):            "slot_not_offered",
		holdBody(999999999, date, "9"):         "slot_not_offered",
		holdBody(court, date, "9,10,11,12,13"): "too_many_slots",
		holdBody(court, late.AddDate(0, 0, 1).Format("2006-01-02"), "9"): "date_out_of_range",
	} {
		status, got, _ := send(t, api, "POST", "/v1/bookings", ana, body)
		want(t, body, status, got, 400, code)
	}
	status, code, _ := send(t, api, "POST", "/v1/bookings", ana, strings.Replace(holdBody(court, date, "9"), bookingVenue, "sample-pasig-pending", 1))
	want(t, "venue that is not approved", status, code, 404, "venue_not_found")
	status, code, _ = send(t, api, "POST", "/v1/bookings", "", holdBody(court, date, "9"))
	want(t, "signed out", status, code, 401, "not_signed_in")
}
