package models

type ListingsProperty struct {
	ID          int64  `json:"id,omitempty"`
	UserID      int64  `json:"user_id"`
	Price       int    `json:"price"`
	ListingType string `json:"listing_type"`
	CreatedAt   int64  `json:"created_at,omitempty"`
	UpdatedAt   int64  `json:"updated_at"`
}

type ResponseListings struct {
	Result  bool        `json:"result"`
	Listing interface{} `json:"listing"`
}
