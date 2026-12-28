package players

import (
	"context"
	"database/sql"
	"errors"
)

var ErrUpcomingBooking = errors.New("the player has an upcoming booking")

type Store struct{ db *sql.DB }

func NewStore(db *sql.DB) *Store { return &Store{db: db} }

// Sync creates the player on their first visit and keeps the email address the
// same as the sign-in. It never overwrites the name the player has here.
func (s *Store) Sync(ctx context.Context, userID, name, email string) (Player, error) {
	var p Player
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO players (clerk_user_id, name, email) VALUES ($1, $2, $3)
		ON CONFLICT (clerk_user_id) DO UPDATE SET email = EXCLUDED.email,
			updated_at = CASE WHEN players.email = EXCLUDED.email
				THEN players.updated_at ELSE now() END
		RETURNING name, email, mobile_number`, userID, name, email).
		Scan(&p.Name, &p.Email, &p.MobileNumber)
	return p, err
}

func (s *Store) Update(ctx context.Context, userID string, d Details) (Player, error) {
	var p Player
	err := s.db.QueryRowContext(ctx, `
		UPDATE players SET name = $2, mobile_number = $3, updated_at = now()
		WHERE clerk_user_id = $1
		RETURNING name, email, mobile_number`, userID, d.Name, d.MobileNumber).
		Scan(&p.Name, &p.Email, &p.MobileNumber)
	return p, err
}

// Delete removes the player's data unless they have a booking that has not ended.
// Past bookings stay without a player, and a hold is given up. It then runs deleteSignIn. When that fails the
// data stays, so the player can sign in and try again.
func (s *Store) Delete(ctx context.Context, userID string, deleteSignIn func() error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// The lock stops a hold being confirmed at the same moment.
	if _, err := tx.ExecContext(ctx, `SELECT 1 FROM players WHERE clerk_user_id = $1 FOR UPDATE`, userID); err != nil {
		return err
	}
	var upcoming bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM bookings b
		JOIN players p ON p.id = b.player_id JOIN booking_slots s ON s.booking_id = b.id
		WHERE p.clerk_user_id = $1 AND b.status = 'confirmed'
		  AND s.starts_at + interval '1 hour' > now())`, userID).Scan(&upcoming); err != nil {
		return err
	}
	if upcoming {
		return ErrUpcomingBooking
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM bookings b USING players p
		WHERE p.id = b.player_id AND p.clerk_user_id = $1 AND b.status <> 'confirmed'`, userID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM players WHERE clerk_user_id = $1`, userID); err != nil {
		return err
	}
	if err := deleteSignIn(); err != nil {
		return err
	}
	return tx.Commit()
}
