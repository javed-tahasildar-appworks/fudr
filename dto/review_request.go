package dto

import "time"

// ReviewRequest is used to receive review creation/update requests
type ReviewRequest struct {
	UserID  string  `json:"userId,omitempty"` // string format of ObjectID
	DishID  string  `json:"dishId,omitempty"` // string format of ObjectID
	Rating  float64 `json:"rating,omitempty"`
	Comment string  `json:"comment,omitempty"`
}

// ReviewResponseData represents the actual data returned in the response
//
//	type ReviewResponseData struct {
//		UserID    string    `json:"userId,omitempty"`
//		DishID    string    `json:"dishId,omitempty"`
//		Rating    float64   `json:"rating,omitempty"`
//		Comment   string    `json:"comment,omitempty"`
//		CreatedAt time.Time `json:"createdAt,omitempty"` // ISO format timestamp
//	}
type ReviewResponseData struct {
	User      UserResponse `json:"user,omitempty"`
	Dish      DishResponse `json:"dish,omitempty"`
	Rating    float64      `json:"rating,omitempty"`
	Comment   string       `json:"comment,omitempty"`
	CreatedAt time.Time    `json:"createdAt,omitempty"` // ISO format timestamp
}

// ReviewResponse wraps the API response format for reviews
type ReviewResponse struct {
	Data  interface{} `json:"data,omitempty"`
	Error string      `json:"error,omitempty"`
}
