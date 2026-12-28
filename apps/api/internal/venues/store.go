package venues

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/lib/pq"
)

var ErrNotFound = errors.New("venue not found")

type Store struct{ db *sql.DB }

func NewStore(db *sql.DB) *Store { return &Store{db: db} }

// today is the current date in the Philippines (BR-19), whatever the server's zone.
const today = `(now() AT TIME ZONE 'Asia/Manila')::date`

func (s *Store) Cities(ctx context.Context) ([]City, error) {
	return collect(ctx, s.db, func(r *sql.Rows, c *City) error {
		return r.Scan(&c.Slug, &c.Name, &c.VenueCount)
	}, `SELECT c.slug, c.name, count(v.id)
		FROM cities c LEFT JOIN venues v ON v.city_id = c.id AND v.status = 'approved'
		GROUP BY c.id ORDER BY c.sort_order`)
}

func (s *Store) Amenities(ctx context.Context) ([]Amenity, error) {
	return collect(ctx, s.db, scanAmenity, `SELECT code, label FROM amenities ORDER BY label`)
}

// orderBy holds the allowed sort orders. Each ends in a unique column, so paging
// never repeats or skips a venue.
var orderBy = map[string]string{
	"name": `v.name, v.id`,
	"courts": `(SELECT count(*) FROM courts k WHERE k.venue_id = v.id AND k.is_active) DESC,
		v.name, v.id`,
}

// Search matches the query against the venue name and its city name. A venue
// matches a setting when it has at least one active court of that kind (AC-03),
// and a maximum price when any rate in effect is at or below it.
func (s *Store) Search(ctx context.Context, p SearchParams) (SearchResult, error) {
	res := SearchResult{Page: p.Page, PageSize: p.PageSize}
	const from = ` FROM venues v JOIN cities c ON c.id = v.city_id
		LEFT JOIN venue_photos p ON p.venue_id = v.id AND p.is_cover
		WHERE v.status = 'approved'
		  AND ($1 = '' OR c.slug = $1)
		  AND ($2 = '' OR v.name ILIKE $2 OR c.name ILIKE $2)
		  AND ($3 = '' OR EXISTS (SELECT 1 FROM courts k
			WHERE k.venue_id = v.id AND k.is_active AND k.setting = $3))
		  AND ($4 = 0 OR EXISTS (SELECT 1 FROM rate_rules r
			WHERE r.venue_id = v.id AND r.price_php <= $4 AND ` + rateInEffect + `))`
	pattern := ""
	if p.Query != "" {
		pattern = "%" + escapeLike(p.Query) + "%"
	}

	if err := s.db.QueryRowContext(ctx, `SELECT count(*)`+from, p.City, pattern, p.Setting, p.MaxPrice).Scan(&res.Total); err != nil {
		return res, fmt.Errorf("count venues: %w", err)
	}

	items, err := collect(ctx, s.db, func(r *sql.Rows, v *Summary) error {
		var hasPhoto bool
		var photo Photo
		err := r.Scan(&v.Slug, &v.Name, &v.City, &v.Barangay, &v.CourtsCount,
			pq.Array(&v.Settings), &v.MinPricePHP, &v.MaxPricePHP,
			&hasPhoto, &photo.Key, &photo.Width, &photo.Height, &photo.Caption, &photo.Credit, &photo.SourceURL)
		if hasPhoto {
			v.CoverPhoto = &photo
		}
		return err
	}, `SELECT v.slug, v.name, c.name, v.barangay,
		(SELECT count(*) FROM courts k WHERE k.venue_id = v.id AND k.is_active),
		ARRAY(SELECT DISTINCT k.setting FROM courts k WHERE k.venue_id = v.id AND k.is_active ORDER BY 1),
		(SELECT min(price_php) FROM rate_rules r WHERE r.venue_id = v.id AND `+rateInEffect+`),
		(SELECT max(price_php) FROM rate_rules r WHERE r.venue_id = v.id AND `+rateInEffect+`),
		p.id IS NOT NULL, coalesce(p.storage_key, ''), coalesce(p.width, 0), coalesce(p.height, 0),
		coalesce(p.caption, ''), coalesce(p.credit, ''), coalesce(p.source_url, '')`+
		from+` ORDER BY `+orderBy[p.Sort]+` LIMIT $5 OFFSET $6`,
		p.City, pattern, p.Setting, p.MaxPrice, p.PageSize, (p.Page-1)*p.PageSize)
	if err != nil {
		return res, fmt.Errorf("search venues: %w", err)
	}
	res.Items = items
	return res, nil
}

const rateInEffect = `r.effective_from <= ` + today + ` AND (r.effective_to IS NULL OR r.effective_to >= ` + today + `)`

// Profile returns ErrNotFound for a venue that exists but is not approved.
func (s *Store) Profile(ctx context.Context, slug string) (Profile, error) {
	var p Profile
	var id int64
	err := s.db.QueryRowContext(ctx, `SELECT v.id, v.slug, v.name, v.description, v.address_line, v.barangay,
			v.postal_code, c.name, c.slug, v.latitude, v.longitude
		FROM venues v JOIN cities c ON c.id = v.city_id
		WHERE v.slug = $1 AND v.status = 'approved'`, slug).
		Scan(&id, &p.Slug, &p.Name, &p.Description, &p.AddressLine, &p.Barangay,
			&p.PostalCode, &p.City, &p.CitySlug, &p.Latitude, &p.Longitude)
	if errors.Is(err, sql.ErrNoRows) {
		return p, ErrNotFound
	}
	if err != nil {
		return p, fmt.Errorf("load venue: %w", err)
	}

	if p.Courts, err = collect(ctx, s.db, func(r *sql.Rows, c *Court) error {
		return r.Scan(&c.Name, &c.Setting, &c.Surface, &c.HasLights, &c.Notes)
	}, `SELECT name, setting, surface, has_lights, notes FROM courts
		WHERE venue_id = $1 AND is_active ORDER BY sort_order, id`, id); err != nil {
		return p, fmt.Errorf("load courts: %w", err)
	}
	if p.Hours, err = collect(ctx, s.db, func(r *sql.Rows, h *Hours) error {
		return r.Scan(&h.DayOfWeek, &h.IsClosed, &h.OpenHour, &h.CloseHour)
	}, `SELECT DISTINCT ON (day_of_week) day_of_week, is_closed, open_hour, close_hour FROM venue_hours
		WHERE venue_id = $1 AND effective_from <= `+today+`
		ORDER BY day_of_week, effective_from DESC`, id); err != nil {
		return p, fmt.Errorf("load hours: %w", err)
	}
	if p.Rates, err = collect(ctx, s.db, func(r *sql.Rows, x *Rate) error {
		return r.Scan(&x.Band, &x.DaysMask, &x.StartHour, &x.EndHour, &x.PricePHP)
	}, `SELECT band, days_mask, start_hour, end_hour, price_php FROM rate_rules r
		WHERE venue_id = $1 AND `+rateInEffect+` ORDER BY band, start_hour, id`, id); err != nil {
		return p, fmt.Errorf("load rates: %w", err)
	}
	if p.Amenities, err = collect(ctx, s.db, scanAmenity, `SELECT a.code, a.label
		FROM venue_amenities va JOIN amenities a ON a.id = va.amenity_id
		WHERE va.venue_id = $1 ORDER BY a.label`, id); err != nil {
		return p, fmt.Errorf("load amenities: %w", err)
	}
	if p.Channels, err = collect(ctx, s.db, func(r *sql.Rows, c *Channel) error {
		return r.Scan(&c.Kind, &c.Value, &c.Label)
	}, `SELECT kind, value, label FROM booking_channels
		WHERE venue_id = $1 ORDER BY sort_order, id`, id); err != nil {
		return p, fmt.Errorf("load booking channels: %w", err)
	}
	if p.Photos, err = collect(ctx, s.db, func(r *sql.Rows, x *Photo) error {
		return r.Scan(&x.Key, &x.Width, &x.Height, &x.Caption, &x.Credit, &x.SourceURL)
	}, `SELECT storage_key, width, height, caption, credit, source_url FROM venue_photos
		WHERE venue_id = $1 ORDER BY is_cover DESC, sort_order, id`, id); err != nil {
		return p, fmt.Errorf("load photos: %w", err)
	}
	return p, nil
}

func scanAmenity(r *sql.Rows, a *Amenity) error { return r.Scan(&a.Code, &a.Label) }

// collect runs a query and scans every row. It returns an empty slice, never
// nil, so lists encode as [] in JSON.
func collect[T any](ctx context.Context, db *sql.DB, scan func(*sql.Rows, *T) error, query string, args ...any) ([]T, error) {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []T{}
	for rows.Next() {
		var v T
		if err := scan(rows, &v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}
