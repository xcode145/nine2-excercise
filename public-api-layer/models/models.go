package models

// Struktur data yang sama dengan Listing Service
type ListingsProperty struct {
	ID          int64  `json:"id"`
	UserID      int64  `json:"user_id"`
	Price       int    `json:"price"`
	ListingType string `json:"listing_type"`
	CreatedAt   int64  `json:"created_at"`
	UpdatedAt   int64  `json:"updated_at"`
}

// Struktur data yang sama dengan User Service
type User struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}

// Struktur untuk respon Public API
type PublicListing struct {
	ID          int64  `json:"id"`
	Price       int    `json:"price"`
	ListingType string `json:"listing_type"`
	CreatedAt   int64  `json:"created_at"`
	UpdatedAt   int64  `json:"updated_at"`
	User        User   `json:"user"`
}
