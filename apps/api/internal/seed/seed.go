// Package seed loads venues from data/venues.csv for local and staging use.
package seed

import (
	"context"
	"database/sql"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

var columns = []string{
	"slug", "name", "description", "address_line", "barangay", "city_slug", "latitude", "longitude",
	"status", "indoor_courts", "outdoor_courts", "surface", "open_hour", "close_hour",
	"off_peak_php", "peak_php", "peak_start_hour", "peak_end_hour", "amenities", "website",
	"photo", "photo_width", "photo_height", "photo_caption", "photo_credit", "photo_source",
}

// Load replaces each venue in the file, matched by slug, in one transaction.
// Venues that are not in the file are left alone.
func Load(ctx context.Context, db *sql.DB, src io.Reader) (int, error) {
	r := csv.NewReader(src)
	header, err := r.Read()
	if err != nil {
		return 0, fmt.Errorf("read header: %w", err)
	}
	if strings.Join(header, ",") != strings.Join(columns, ",") {
		return 0, fmt.Errorf("unexpected columns, want: %s", strings.Join(columns, ","))
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	count := 0
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			return count, tx.Commit()
		}
		if err != nil {
			return 0, err
		}
		line, _ := r.FieldPos(0)
		row := row{fields: make(map[string]string, len(columns))}
		for i, name := range columns {
			row.fields[name] = strings.TrimSpace(rec[i])
		}
		if err := insert(ctx, tx, &row); err != nil {
			return 0, fmt.Errorf("line %d (%s): %w", line, row.fields["slug"], err)
		}
		count++
	}
}

func insert(ctx context.Context, tx *sql.Tx, r *row) error {
	f := r.fields
	lat, lng := r.float("latitude"), r.float("longitude")
	indoor, outdoor := r.int("indoor_courts"), r.int("outdoor_courts")
	open, closing := r.int("open_hour"), r.int("close_hour")
	offPeak, peak := r.int("off_peak_php"), r.int("peak_php")
	peakStart, peakEnd := r.int("peak_start_hour"), r.int("peak_end_hour")
	if r.err != nil {
		return r.err
	}

	var cityID int64
	err := tx.QueryRowContext(ctx, `SELECT id FROM cities WHERE slug = $1`, f["city_slug"]).Scan(&cityID)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("city %q is not in Metro Manila", f["city_slug"])
	} else if err != nil {
		return err
	}

	// Sample bookings go with their venue. Seeding is refused in production.
	if _, err := tx.ExecContext(ctx, `DELETE FROM bookings USING venues
		WHERE venues.id = bookings.venue_id AND venues.slug = $1`, f["slug"]); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM venues WHERE slug = $1`, f["slug"]); err != nil {
		return err
	}
	var id int64
	if err := tx.QueryRowContext(ctx, `INSERT INTO venues
		(slug, name, description, address_line, barangay, city_id, latitude, longitude, status, approved_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, CASE WHEN $9 = 'approved' THEN now() END) RETURNING id`,
		f["slug"], f["name"], f["description"], f["address_line"], f["barangay"], cityID, lat, lng, f["status"]).
		Scan(&id); err != nil {
		return err
	}

	for i := 1; i <= indoor+outdoor; i++ {
		setting := "indoor"
		if i > indoor {
			setting = "outdoor"
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO courts (venue_id, name, setting, surface, has_lights, sort_order)
			VALUES ($1, $2, $3, $4, true, $5)`, id, fmt.Sprintf("Court %d", i), setting, f["surface"], i); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO venue_hours (venue_id, day_of_week, open_hour, close_hour, effective_from)
		SELECT $1, d, $2, $3, DATE '2026-01-01' FROM generate_series(0, 6) d`, id, open, closing); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO rate_rules (venue_id, band, start_hour, end_hour, price_php, effective_from)
		VALUES ($1, 'off_peak', $2, $3, $4, DATE '2026-01-01'), ($1, 'peak', $5, $6, $7, DATE '2026-01-01')`,
		id, open, closing, offPeak, peakStart, peakEnd, peak); err != nil {
		return err
	}
	for _, code := range strings.Split(f["amenities"], ";") {
		if code = strings.TrimSpace(code); code == "" {
			continue
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO venue_amenities (venue_id, amenity_id)
			SELECT $1, id FROM amenities WHERE code = $2`, id, code)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return fmt.Errorf("unknown amenity %q", code)
		}
	}
	if f["website"] != "" {
		if _, err := tx.ExecContext(ctx, `INSERT INTO booking_channels (venue_id, kind, value, label)
			VALUES ($1, 'website', $2, 'Venue website')`, id, f["website"]); err != nil {
			return err
		}
	}
	if f["photo"] != "" {
		width, height := r.int("photo_width"), r.int("photo_height")
		if r.err != nil {
			return r.err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO venue_photos
			(venue_id, storage_key, width, height, caption, credit, source_url, is_cover)
			VALUES ($1, $2, $3, $4, $5, $6, $7, true)`,
			id, f["photo"], width, height, f["photo_caption"], f["photo_credit"], f["photo_source"]); err != nil {
			return err
		}
	}
	return nil
}

// row keeps the first parse error so callers can check once.
type row struct {
	fields map[string]string
	err    error
}

func (r *row) int(name string) int {
	n, err := strconv.Atoi(r.fields[name])
	if (err != nil || n < 0) && r.err == nil {
		r.err = fmt.Errorf("%s: %q is not a whole number", name, r.fields[name])
	}
	return n
}

func (r *row) float(name string) float64 {
	n, err := strconv.ParseFloat(r.fields[name], 64)
	if err != nil && r.err == nil {
		r.err = fmt.Errorf("%s: %q is not a number", name, r.fields[name])
	}
	return n
}
