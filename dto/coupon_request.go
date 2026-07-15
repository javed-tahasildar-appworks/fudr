package dto

import "time"

// CouponRequest is used for creating or updating a coupon
type CouponRequest struct {
	Code          string    `json:"code,omitempty"`          // e.g. "SOAP30OFF"
	DiscountValue float64   `json:"discountValue,omitempty"` // e.g. 30
	DiscountUnit  string    `json:"discountUnit,omitempty"`  // "PERCENT" or "FLAT"
	ValidFrom     time.Time `json:"validFrom,omitempty"`
	ValidUntil    time.Time `json:"validUntil,omitempty"`
	MaxUsage      int       `json:"maxUsage,omitempty"`
}

// CouponResponseData represents a single coupon in the response
type CouponResponseData struct {
	ID            string    `json:"id,omitempty"`
	Code          string    `json:"code,omitempty"`
	DiscountValue float64   `json:"discountValue,omitempty"`
	DiscountUnit  string    `json:"discountUnit,omitempty"`
	ValidFrom     time.Time `json:"validFrom,omitempty"`
	ValidUntil    time.Time `json:"validUntil,omitempty"`
	MaxUsage      int       `json:"maxUsage,omitempty"`
}

// CouponResponse wraps the API response for coupons
type CouponResponse struct {
	Data  interface{} `json:"data,omitempty"` // can be CouponResponseData or []CouponResponseData
	Error string      `json:"error,omitempty"`
}
