package venues

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// bookingDays is how many days ahead a slot can be booked (BR-05).
const bookingDays = 14

const dateFormat = "2006-01-02"

const (
	SlotFree        = "free"
	SlotPast        = "past"
	SlotUnavailable = "unavailable"
)

// DateRangeError means the date is outside the days that can be booked.
type DateRangeError struct{ First, Last string }

func (e DateRangeError) Error() string {
	return fmt.Sprintf("date must be from %s to %s", e.First, e.Last)
}

// closure is a time that cannot be booked, because of a block or a booking. It is
// on one court, or on every court when CourtID is null, and for the whole day when
// StartHour is null.
type closure struct {
	CourtID            sql.NullInt64
	StartHour, EndHour sql.NullInt64
}

type courtRow struct {
	ID            int64
	Name, Setting string
}

// Availability lists every court's one-hour slots for a date, or for today when
// date is empty. A slot after midnight belongs to the evening it follows, so 25
// on Monday is 1 AM on Tuesday.
func (s *Store) Availability(ctx context.Context, slug, date string) (Availability, error) {
	var a Availability
	var id int64
	err := s.db.QueryRowContext(ctx, `SELECT id FROM venues WHERE slug = $1 AND status = 'approved'`, slug).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return a, ErrNotFound
	}
	if err != nil {
		return a, fmt.Errorf("find venue: %w", err)
	}

	if err := s.db.QueryRowContext(ctx, `SELECT `+today+`::text, (`+today+` + $1::int)::text`, bookingDays).
		Scan(&a.FirstDate, &a.LastDate); err != nil {
		return a, fmt.Errorf("load date range: %w", err)
	}
	if date == "" {
		date = a.FirstDate
	}
	// Dates in this format sort as text.
	if date < a.FirstDate || date > a.LastDate {
		return a, DateRangeError{a.FirstDate, a.LastDate}
	}
	a.Date = date

	// Hours since the date began in the Philippines, negative for a later date.
	var elapsed float64
	if err := s.db.QueryRowContext(ctx,
		`SELECT extract(epoch FROM (now() AT TIME ZONE 'Asia/Manila') - $1::date) / 3600`, date).
		Scan(&elapsed); err != nil {
		return a, fmt.Errorf("load time: %w", err)
	}

	hours, err := collect(ctx, s.db, func(r *sql.Rows, h *Hours) error {
		return r.Scan(&h.IsClosed, &h.OpenHour, &h.CloseHour)
	}, `SELECT is_closed, open_hour, close_hour FROM venue_hours
		WHERE venue_id = $1 AND day_of_week = extract(dow FROM $2::date) AND effective_from <= $2::date
		ORDER BY effective_from DESC LIMIT 1`, id, date)
	if err != nil {
		return a, fmt.Errorf("load hours: %w", err)
	}
	// Peak sorts last, so it overwrites off-peak where both cover an hour.
	rates, err := collect(ctx, s.db, func(r *sql.Rows, x *Rate) error {
		return r.Scan(&x.Band, &x.StartHour, &x.EndHour, &x.PricePHP)
	}, `SELECT band, start_hour, end_hour, price_php FROM rate_rules
		WHERE venue_id = $1 AND effective_from <= $2::date
		  AND (effective_to IS NULL OR effective_to >= $2::date)
		  AND days_mask & (1 << extract(dow FROM $2::date)::int) <> 0
		ORDER BY band = 'peak', effective_from, id`, id, date)
	if err != nil {
		return a, fmt.Errorf("load rates: %w", err)
	}
	courts, err := collect(ctx, s.db, func(r *sql.Rows, c *courtRow) error {
		return r.Scan(&c.ID, &c.Name, &c.Setting)
	}, `SELECT id, name, setting FROM courts WHERE venue_id = $1 AND is_active ORDER BY sort_order, id`, id)
	if err != nil {
		return a, fmt.Errorf("load courts: %w", err)
	}
	closures, err := collect(ctx, s.db, func(r *sql.Rows, c *closure) error {
		return r.Scan(&c.CourtID, &c.StartHour, &c.EndHour)
	}, `SELECT court_id, start_hour, end_hour FROM venue_closures WHERE venue_id = $1 AND date = $2::date`, id, date)
	if err != nil {
		return a, fmt.Errorf("load closures: %w", err)
	}

	// Slots in a booking or a running hold close their hour like a block does. They
	// are matched by real time, because 1 AM can belong to two dates.
	taken, err := collect(ctx, s.db, func(r *sql.Rows, c *closure) error {
		return r.Scan(&c.CourtID, &c.StartHour, &c.EndHour)
	}, `SELECT court_id, hour, hour + 1 FROM (
			SELECT s.court_id, (extract(epoch FROM (s.starts_at AT TIME ZONE 'Asia/Manila') - $2::date) / 3600)::int AS hour
			FROM booking_slots s JOIN bookings b ON b.id = s.booking_id
			WHERE b.venue_id = $1 AND s.is_active
			  AND b.date BETWEEN $2::date - 1 AND $2::date + 1
			  AND (b.status = 'confirmed' OR b.hold_expires_at > now())
		) x`, id, date)
	if err != nil {
		return a, fmt.Errorf("load bookings: %w", err)
	}
	closures = append(closures, taken...)

	a.Hours = slotHours(hours, rates)
	a.Courts = courtSlots(courts, a.Hours, closures, elapsed)
	return a, nil
}

// slotHours lists the start of each slot in the opening hours with its price.
func slotHours(hours []Hours, rates []Rate) []SlotHour {
	out := []SlotHour{}
	if len(hours) == 0 || hours[0].IsClosed || hours[0].OpenHour == nil || hours[0].CloseHour == nil {
		return out
	}
	for hour := *hours[0].OpenHour; hour < *hours[0].CloseHour; hour++ {
		slot := SlotHour{Hour: hour}
		for _, r := range rates {
			if r.StartHour <= hour && hour < r.EndHour {
				slot.Band, slot.PricePHP = &r.Band, &r.PricePHP
			}
		}
		out = append(out, slot)
	}
	return out
}

// courtSlots gives each court one status per slot hour. It never says why a slot
// is unavailable, because visitors must not learn who holds it.
func courtSlots(courts []courtRow, hours []SlotHour, closures []closure, elapsed float64) []CourtSlots {
	out := []CourtSlots{}
	for _, c := range courts {
		row := CourtSlots{ID: c.ID, Name: c.Name, Setting: c.Setting, Slots: []string{}}
		for _, h := range hours {
			status := SlotFree
			for _, x := range closures {
				if x.covers(c.ID, h.Hour) {
					status = SlotUnavailable
				}
			}
			// A slot can be booked only before it starts (BR-05).
			if float64(h.Hour) <= elapsed {
				status = SlotPast
			}
			row.Slots = append(row.Slots, status)
		}
		out = append(out, row)
	}
	return out
}

func (c closure) covers(courtID int64, hour int) bool {
	if c.CourtID.Valid && c.CourtID.Int64 != courtID {
		return false
	}
	return !c.StartHour.Valid || c.StartHour.Int64 <= int64(hour) && int64(hour) < c.EndHour.Int64
}

// ValidDate accepts an empty date or a real one written as YYYY-MM-DD.
func ValidDate(s string) bool {
	if s == "" {
		return true
	}
	_, err := time.Parse(dateFormat, s)
	return err == nil
}
