package dto

import "time"

// OrderItemDTO represents a single item in an order
type OrderItemDTO struct {
	DishID   string  `json:"dishId,omitempty"` // ObjectID as string
	Name     string  `json:"name,omitempty"`
	Price    float64 `json:"price,omitempty"`
	Quantity int     `json:"quantity,omitempty"`
	Subtotal float64 `json:"subtotal,omitempty"`
}

// OrderStatusDTO tracks status changes over time
type OrderStatusDTO struct {
	Status    string    `json:"status,omitempty"`
	Timestamp time.Time `json:"timestamp,omitempty"`
}

// DeliveryInfoDTO provides delivery-related details
type DeliveryInfoDTO struct {
	PartnerName       string    `json:"partnerName,omitempty"`
	TrackingID        string    `json:"trackingId,omitempty"`
	EstimatedDelivery time.Time `json:"estimatedDelivery,omitempty"`
}

// OrderRequest is used for creating or updating orders
type OrderRequest struct {
	UserID        string           `json:"userId,omitempty"`
	Items         []OrderItemDTO   `json:"items,omitempty"`
	TotalItems    int              `json:"totalItems,omitempty"`
	SubTotal      float64          `json:"subTotal,omitempty"`
	Tax           float64          `json:"tax,omitempty"`
	Total         float64          `json:"total,omitempty"`
	Status        string           `json:"status,omitempty"`
	StatusHistory []OrderStatusDTO `json:"statusHistory,omitempty"`
	OrderDate     time.Time        `json:"orderDate,omitempty"`
	Delivery      *DeliveryInfoDTO `json:"delivery,omitempty"`
	PaymentID     string           `json:"paymentId,omitempty"`
	PaymentStatus string           `json:"paymentStatus,omitempty"`
	CouponCode    string           `json:"couponCode,omitempty"`
}

// OrderResponseData represents a single order response
type OrderResponseData struct {
	UserID        string           `json:"userId,omitempty"`
	Items         []OrderItemDTO   `json:"items,omitempty"`
	TotalItems    int              `json:"totalItems,omitempty"`
	SubTotal      float64          `json:"subTotal,omitempty"`
	Tax           float64          `json:"tax,omitempty"`
	Total         float64          `json:"total,omitempty"`
	Status        string           `json:"status,omitempty"`
	StatusHistory []OrderStatusDTO `json:"statusHistory,omitempty"`
	OrderDate     time.Time        `json:"orderDate,omitempty"`
	Delivery      *DeliveryInfoDTO `json:"delivery,omitempty"`
	PaymentID     string           `json:"paymentId,omitempty"`
	PaymentStatus string           `json:"paymentStatus,omitempty"`
	CouponCode    string           `json:"couponCode,omitempty"`
	CreatedAt     time.Time        `json:"createdAt,omitempty"`
	UpdatedAt     time.Time        `json:"updatedAt,omitempty"`
	IsDeleted     bool             `json:"isDeleted,omitempty"`
}

// OrderResponse is the standard API response format
type OrderResponse struct {
	Data  interface{} `json:"data,omitempty"` // could be OrderResponseData or list of it
	Error string      `json:"error,omitempty"`
}
