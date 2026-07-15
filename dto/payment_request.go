package dto

import "time"

// PaymentGatewayResponseDTO represents the nested gateway response details
type PaymentGatewayResponseDTO struct {
	Provider  string `json:"provider,omitempty"`  // e.g., razorpay
	PaymentID string `json:"paymentId,omitempty"` // e.g., pay_KT12345AB
	Signature string `json:"signature,omitempty"` // Signature from gateway
	OrderID   string `json:"orderId,omitempty"`   // Gateway-specific order ID
}

// PaymentRequest is used when creating or updating a payment
type PaymentRequest struct {
	OrderID                string                     `json:"orderId,omitempty"` // Mongo ObjectID in string format
	UserID                 string                     `json:"userId,omitempty"`  // Mongo ObjectID in string format
	Amount                 float64                    `json:"amount,omitempty"`
	Currency               string                     `json:"currency,omitempty"`
	Status                 string                     `json:"status,omitempty"`        // success | failed | pending
	PaymentMethod          string                     `json:"paymentMethod,omitempty"` // e.g., razorpay, cod
	TransactionID          string                     `json:"transactionId,omitempty"` // from payment gateway
	PaymentGatewayResponse *PaymentGatewayResponseDTO `json:"paymentGatewayResponse,omitempty"`

	RefundStatus string `json:"refundStatus,omitempty"` // e.g., requested, processed
	ErrorMessage string `json:"errorMessage,omitempty"`
	ErrorCode    string `json:"errorCode,omitempty"`
}

// PaymentResponseData represents the detailed payment info in response
type PaymentResponseData struct {
	OrderID                string                     `json:"orderId,omitempty"`
	UserID                 string                     `json:"userId,omitempty"`
	Amount                 float64                    `json:"amount,omitempty"`
	Currency               string                     `json:"currency,omitempty"`
	Status                 string                     `json:"status,omitempty"`
	PaymentMethod          string                     `json:"paymentMethod,omitempty"`
	TransactionID          string                     `json:"transactionId,omitempty"`
	PaymentGatewayResponse *PaymentGatewayResponseDTO `json:"paymentGatewayResponse,omitempty"`

	RefundStatus string `json:"refundStatus,omitempty"`
	ErrorMessage string `json:"errorMessage,omitempty"`
	ErrorCode    string `json:"errorCode,omitempty"`

	IsDeleted bool      `json:"isDeleted,omitempty"`
	CreatedAt time.Time `json:"createdAt,omitempty"`
	UpdatedAt time.Time `json:"updatedAt,omitempty"`
}

// PaymentResponse wraps the API response
type PaymentResponse struct {
	Data  interface{} `json:"data,omitempty"`
	Error string      `json:"error,omitempty"`
}
