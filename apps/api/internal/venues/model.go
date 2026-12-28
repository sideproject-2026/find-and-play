// Package venues is the public discovery module: cities, amenities, search and
// venue profiles. Only approved venues ever leave it (BR-01).
package venues

type City struct {
	Slug       string `json:"slug"`
	Name       string `json:"name"`
	VenueCount int    `json:"venueCount"`
}

type Amenity struct {
	Code  string `json:"code"`
	Label string `json:"label"`
}

// Photo is an image of a venue. Key is its path in photo storage, and Caption
// describes it for people who cannot see it.
type Photo struct {
	Key       string `json:"key"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	Caption   string `json:"caption"`
	Credit    string `json:"credit"`
	SourceURL string `json:"sourceUrl"`
}

// Summary is one search result. Prices are whole pesos per court per hour, and
// null when the venue has no rate in effect.
type Summary struct {
	Slug        string   `json:"slug"`
	Name        string   `json:"name"`
	City        string   `json:"city"`
	Barangay    string   `json:"barangay"`
	CourtsCount int      `json:"courtsCount"`
	Settings    []string `json:"settings"`
	MinPricePHP *int     `json:"minPricePhp"`
	MaxPricePHP *int     `json:"maxPricePhp"`
	CoverPhoto  *Photo   `json:"coverPhoto"` // null when the venue has none
}

type SearchParams struct {
	City     string
	Query    string
	Setting  string // "indoor", "outdoor" or "" for both
	MaxPrice int    // whole pesos per court per hour, 0 for any
	Sort     string // "name" or "courts"
	Page     int
	PageSize int
}

type SearchResult struct {
	Items    []Summary `json:"items"`
	Total    int       `json:"total"`
	Page     int       `json:"page"`
	PageSize int       `json:"pageSize"`
}

type Court struct {
	Name      string `json:"name"`
	Setting   string `json:"setting"`
	Surface   string `json:"surface"`
	HasLights bool   `json:"hasLights"`
	Notes     string `json:"notes"`
}

// Hours is one weekday. CloseHour above 24 is past midnight.
type Hours struct {
	DayOfWeek int  `json:"dayOfWeek"`
	IsClosed  bool `json:"isClosed"`
	OpenHour  *int `json:"openHour"`
	CloseHour *int `json:"closeHour"`
}

type Rate struct {
	Band      string `json:"band"`
	DaysMask  int    `json:"daysMask"`
	StartHour int    `json:"startHour"`
	EndHour   int    `json:"endHour"`
	PricePHP  int    `json:"pricePhp"`
}

// SlotHour is the start of a one-hour slot. Band and price are null when no rate
// covers it.
type SlotHour struct {
	Hour     int     `json:"hour"`
	Band     *string `json:"band"`
	PricePHP *int    `json:"pricePhp"`
}

// CourtSlots has one status for each of Availability.Hours, in the same order:
// free, past or unavailable.
type CourtSlots struct {
	ID      int64    `json:"id"`
	Name    string   `json:"name"`
	Setting string   `json:"setting"`
	Slots   []string `json:"slots"`
}

// Availability is one date at a venue. FirstDate and LastDate are the days that
// can be asked for. Hours is empty when the venue is closed.
type Availability struct {
	Date      string       `json:"date"`
	FirstDate string       `json:"firstDate"`
	LastDate  string       `json:"lastDate"`
	Hours     []SlotHour   `json:"hours"`
	Courts    []CourtSlots `json:"courts"`
}

type Channel struct {
	Kind  string `json:"kind"`
	Value string `json:"value"`
	Label string `json:"label"`
}

type Profile struct {
	Slug        string    `json:"slug"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	AddressLine string    `json:"addressLine"`
	Barangay    string    `json:"barangay"`
	PostalCode  string    `json:"postalCode"`
	City        string    `json:"city"`
	CitySlug    string    `json:"citySlug"`
	Latitude    float64   `json:"latitude"`
	Longitude   float64   `json:"longitude"`
	Courts      []Court   `json:"courts"`
	Hours       []Hours   `json:"hours"`
	Rates       []Rate    `json:"rates"`
	Amenities   []Amenity `json:"amenities"`
	Channels    []Channel `json:"channels"`
	Photos      []Photo   `json:"photos"` // cover first
}
