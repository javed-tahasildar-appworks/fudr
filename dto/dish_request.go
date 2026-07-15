package dto

import "time"

// DishRequest is used for creating or updating a dish
type DishRequest struct {
	Name           string  `json:"name,omitempty"`
	Description    string  `json:"description,omitempty"`
	Category       string  `json:"category,omitempty"`
	Type           string  `json:"type,omitempty"` // veg, non-veg, etc.
	Price          float64 `json:"price,omitempty"`
	InventoryCount int     `json:"inventoryCount,omitempty"`
	ImageURL       string  `json:"imageUrl,omitempty"`
}

// DishResponseData represents a single dish in the response
type DishResponseData struct {
	ID             string    `json:"id,omitempty"`
	Name           string    `json:"name,omitempty"`
	Description    string    `json:"description,omitempty"`
	Category       string    `json:"category,omitempty"`
	Type           string    `json:"type,omitempty"`
	Price          float64   `json:"price,omitempty"`
	InventoryCount int       `json:"inventoryCount,omitempty"`
	ImageURL       string    `json:"imageUrl,omitempty"`
	AvgRating      float64   `json:"avgRating,omitempty"`
	RatingCount    int       `json:"ratingCount,omitempty"`
	CreatedAt      time.Time `json:"createdAt,omitempty"`
}

// DishResponse wraps the dish API response
type DishResponse struct {
	Data  interface{} `json:"data,omitempty"` // can be DishResponseData or []DishResponseData
	Error string      `json:"error,omitempty"`
}
