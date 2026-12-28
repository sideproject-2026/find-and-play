// Package bookings lets a signed-in player hold slots and confirm them (US-06).
// There is no online payment for now, so the player confirms and pays the venue
// (docs/decisions/0003-booking-without-payment.md).
package bookings

const (
	statusHeld      = "held"
	statusConfirmed = "confirmed"
)

// HoldRequest asks for one court on one date (BR-06). Hours are slot starts, and
// 25 is 1 AM after that evening.
type HoldRequest struct {
	VenueSlug string `json:"venueSlug"`
	CourtID   int64  `json:"courtId"`
	Date      string `json:"date"`
	Hours     []int  `json:"hours"`
}

type Slot struct {
	Hour     int `json:"hour"`
	PricePHP int `json:"pricePhp"`
}

// Booking is only ever returned to the player who made it. Status is held,
// confirmed, released or expired. SecondsLeft is 0 unless it is held.
type Booking struct {
	Reference   string `json:"reference"`
	Status      string `json:"status"`
	VenueSlug   string `json:"venueSlug"`
	VenueName   string `json:"venueName"`
	Address     string `json:"address"`
	CourtID     int64  `json:"courtId"`
	Court       string `json:"court"`
	Date        string `json:"date"`
	Slots       []Slot `json:"slots"`
	TotalPHP    int    `json:"totalPhp"`
	SecondsLeft int    `json:"secondsLeft"`
}
