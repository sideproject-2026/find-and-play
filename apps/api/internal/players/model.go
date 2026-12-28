// Package players holds the signed-in player's own account (US-05).
package players

// Player is only ever returned to the player it describes. Name and
// MobileNumber are empty until the player adds them.
type Player struct {
	Name         string `json:"name"`
	Email        string `json:"email"`
	MobileNumber string `json:"mobileNumber"`
}

// Details are the parts of an account the player can change here. The email
// address belongs to the sign-in, so it changes in Clerk.
type Details struct {
	Name         string `json:"name"`
	MobileNumber string `json:"mobileNumber"`
}
