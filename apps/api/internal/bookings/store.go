package bookings

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"slices"

	"github.com/lib/pq"

	"github.com/sideproject-2026/find-and-play/apps/api/internal/venues"
)

// holdMinutes is how long slots are kept while the player checks them (BR-07).
const holdMinutes = 10

var (
	ErrNotFound       = errors.New("booking not found")
	ErrNoPlayer       = errors.New("player not found")
	ErrNotOffered     = errors.New("slot is not offered")
	ErrStarted        = errors.New("slot has started")
	ErrSlotTaken      = errors.New("slot is taken")
	ErrHoldExists     = errors.New("player already has a hold")
	ErrHoldEnded      = errors.New("hold has ended")
	ErrDetailsMissing = errors.New("player has no name or mobile number")
	ErrConfirmed      = errors.New("booking is confirmed")
)

type Store struct {
	db     *sql.DB
	venues *venues.Store
}

func NewStore(db *sql.DB, v *venues.Store) *Store { return &Store{db: db, venues: v} }

// ActiveHold returns the reference of the player's current hold, or "".
func (s *Store) ActiveHold(ctx context.Context, userID string) (string, error) {
	var reference string
	err := s.db.QueryRowContext(ctx, `SELECT b.reference
		FROM bookings b JOIN players p ON p.id = b.player_id
		WHERE p.clerk_user_id = $1 AND b.status = 'held' AND b.hold_expires_at > now()`, userID).Scan(&reference)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return reference, err
}

// Hold keeps the slots for the player for 10 minutes and returns the reference.
func (s *Store) Hold(ctx context.Context, userID string, req HoldRequest) (string, error) {
	// Checked first, or a second press would call the player's own slots taken.
	if held, err := s.ActiveHold(ctx, userID); err != nil {
		return "", err
	} else if held != "" {
		return "", ErrHoldExists
	}
	a, err := s.venues.Availability(ctx, req.VenueSlug, req.Date)
	if err != nil {
		return "", err
	}
	prices, err := priceSlots(a, req.CourtID, req.Hours)
	if err != nil {
		return "", err
	}
	reference, err := newReference()
	if err != nil {
		return "", err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	// Locking the player keeps them to one hold, however fast they press (BR-20).
	playerID, err := lockPlayer(ctx, tx, userID)
	if err != nil {
		return "", err
	}
	var holding bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM bookings
		WHERE player_id = $1 AND status = 'held' AND hold_expires_at > now())`, playerID).Scan(&holding); err != nil {
		return "", err
	}
	if holding {
		return "", ErrHoldExists
	}
	// Players who want the same court take turns. The unique index on
	// booking_slots then decides who gets a slot.
	if _, err := tx.ExecContext(ctx, `SELECT 1 FROM courts WHERE id = $1 FOR UPDATE`, req.CourtID); err != nil {
		return "", err
	}
	// Free the slots of holds that ran out on this court.
	if _, err := tx.ExecContext(ctx, `WITH ended AS (
			UPDATE bookings SET status = 'expired', ended_at = hold_expires_at
			WHERE court_id = $1 AND status = 'held' AND hold_expires_at <= now()
			RETURNING id)
		UPDATE booking_slots SET is_active = false FROM ended WHERE booking_id = ended.id`, req.CourtID); err != nil {
		return "", fmt.Errorf("free expired holds: %w", err)
	}
	var id int64
	if err := tx.QueryRowContext(ctx, `INSERT INTO bookings
			(reference, venue_id, court_id, player_id, date, hold_expires_at)
		SELECT $1, venue_id, id, $3, $4, now() + make_interval(mins => $5) FROM courts WHERE id = $2
		RETURNING id`, reference, req.CourtID, playerID, a.Date, holdMinutes).Scan(&id); err != nil {
		return "", fmt.Errorf("insert booking: %w", err)
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO booking_slots (booking_id, court_id, hour, starts_at, price_php)
		SELECT $1, $2, x.hour, ($3::date + make_interval(hours => x.hour)) AT TIME ZONE 'Asia/Manila', x.price
		FROM unnest($4::int[], $5::int[]) AS x (hour, price)`,
		id, req.CourtID, a.Date, pq.Array(req.Hours), pq.Array(prices))
	var pqErr *pq.Error
	if errors.As(err, &pqErr) && pqErr.Constraint == "booking_slots_taken_idx" {
		return "", ErrSlotTaken
	}
	if err != nil {
		return "", fmt.Errorf("insert slots: %w", err)
	}
	return reference, tx.Commit()
}

// priceSlots checks that the court offers every hour and returns their prices.
func priceSlots(a venues.Availability, courtID int64, hours []int) ([]int, error) {
	c := slices.IndexFunc(a.Courts, func(c venues.CourtSlots) bool { return c.ID == courtID })
	if c < 0 {
		return nil, ErrNotOffered
	}
	prices := []int{}
	for _, hour := range hours {
		i := slices.IndexFunc(a.Hours, func(h venues.SlotHour) bool { return h.Hour == hour })
		if i < 0 || a.Hours[i].PricePHP == nil {
			return nil, ErrNotOffered
		}
		switch a.Courts[c].Slots[i] {
		case venues.SlotFree:
			prices = append(prices, *a.Hours[i].PricePHP)
		case venues.SlotPast:
			return nil, ErrStarted
		default:
			return nil, ErrSlotTaken
		}
	}
	return prices, nil
}

func (s *Store) Get(ctx context.Context, userID, reference string) (Booking, error) {
	b := Booking{Slots: []Slot{}}
	var id int64
	err := s.db.QueryRowContext(ctx, `SELECT b.id, b.reference,
			CASE WHEN b.status = 'held' AND b.hold_expires_at <= now() THEN 'expired' ELSE b.status END,
			v.slug, v.name, concat_ws(', ', v.address_line, NULLIF(v.barangay, ''), c.name),
			k.id, k.name, b.date::text,
			CASE WHEN b.status = 'held'
				THEN greatest(ceil(extract(epoch FROM b.hold_expires_at - now())), 0)::int ELSE 0 END
		FROM bookings b
		JOIN players p ON p.id = b.player_id
		JOIN venues v ON v.id = b.venue_id
		JOIN cities c ON c.id = v.city_id
		JOIN courts k ON k.id = b.court_id
		WHERE b.reference = $1 AND p.clerk_user_id = $2`, reference, userID).
		Scan(&id, &b.Reference, &b.Status, &b.VenueSlug, &b.VenueName, &b.Address,
			&b.CourtID, &b.Court, &b.Date, &b.SecondsLeft)
	if errors.Is(err, sql.ErrNoRows) {
		return b, ErrNotFound
	}
	if err != nil {
		return b, fmt.Errorf("load booking: %w", err)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT hour, price_php FROM booking_slots WHERE booking_id = $1 ORDER BY hour`, id)
	if err != nil {
		return b, fmt.Errorf("load slots: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var x Slot
		if err := rows.Scan(&x.Hour, &x.PricePHP); err != nil {
			return b, err
		}
		b.Slots = append(b.Slots, x)
		b.TotalPHP += x.PricePHP
	}
	return b, rows.Err()
}

// Confirm turns a hold into a booking. Confirming twice changes nothing.
func (s *Store) Confirm(ctx context.Context, userID, reference string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// The lock also stops the account being deleted at the same moment.
	playerID, err := lockPlayer(ctx, tx, userID)
	if err != nil {
		return err
	}
	var status string
	var running, hasDetails bool
	err = tx.QueryRowContext(ctx, `SELECT b.status, b.hold_expires_at > now(), p.name <> '' AND p.mobile_number <> ''
		FROM bookings b JOIN players p ON p.id = b.player_id
		WHERE b.reference = $1 AND b.player_id = $2 FOR UPDATE OF b`, reference, playerID).
		Scan(&status, &running, &hasDetails)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return ErrNotFound
	case err != nil:
		return err
	case status == statusConfirmed:
		return nil
	case status != statusHeld || !running:
		return ErrHoldEnded
	case !hasDetails:
		return ErrDetailsMissing
	}
	if _, err := tx.ExecContext(ctx, `UPDATE bookings SET status = 'confirmed', confirmed_at = now()
		WHERE reference = $1`, reference); err != nil {
		return err
	}
	return tx.Commit()
}

// Release gives the slots back. A hold that has already ended stays ended.
func (s *Store) Release(ctx context.Context, userID, reference string) error {
	b, err := s.Get(ctx, userID, reference)
	if err != nil {
		return err
	}
	// Both tables change in one statement, and only while it is still a hold.
	res, err := s.db.ExecContext(ctx, `WITH ended AS (
			UPDATE bookings SET status = 'released', ended_at = now()
			WHERE reference = $1 AND status = 'held' RETURNING id)
		UPDATE booking_slots SET is_active = false FROM ended WHERE booking_id = ended.id`, reference)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n > 0 {
		return err
	}
	if b, err = s.Get(ctx, userID, reference); err != nil {
		return err
	}
	if b.Status == statusConfirmed {
		return ErrConfirmed
	}
	return nil
}

func lockPlayer(ctx context.Context, tx *sql.Tx, userID string) (int64, error) {
	var id int64
	err := tx.QueryRowContext(ctx, `SELECT id FROM players WHERE clerk_user_id = $1 FOR UPDATE`, userID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNoPlayer
	}
	return id, err
}

// newReference is short enough to read out at the venue. It leaves out letters
// and digits that look alike.
func newReference() (string, error) {
	const letters = "23456789ABCDEFGHJKMNPQRSTUVWXYZ"
	out := make([]byte, 8)
	for i := range out {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(letters))))
		if err != nil {
			return "", err
		}
		out[i] = letters[n.Int64()]
	}
	return "FP-" + string(out), nil
}
