package payment

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type PaymentGatewayResponse struct {
	Provider  string `bson:"provider" json:"provider"`   // e.g., razorpay
	PaymentID string `bson:"paymentId" json:"paymentId"` // e.g., pay_KT12345AB
	Signature string `bson:"signature" json:"signature"` // Signature from gateway
	OrderID   string `bson:"orderId" json:"orderId"`     // Gateway-specific order ID
}

type PaymentModel struct {
	ID                     primitive.ObjectID     `bson:"_id,omitempty" json:"id,omitempty"`
	OrderID                primitive.ObjectID     `bson:"orderId" json:"orderId"`
	UserID                 primitive.ObjectID     `bson:"userId" json:"userId"`
	Amount                 float64                `bson:"amount" json:"amount"`
	Currency               string                 `bson:"currency" json:"currency"`           // e.g., INR
	Status                 string                 `bson:"status" json:"status"`               // success, failed, pending
	PaymentMethod          string                 `bson:"paymentMethod" json:"paymentMethod"` // razorpay, cash_on_delivery
	TransactionID          string                 `bson:"transactionId" json:"transactionId"` // from payment gateway
	PaymentGatewayResponse PaymentGatewayResponse `bson:"paymentGatewayResponse" json:"paymentGatewayResponse"`

	RefundStatus string `bson:"refundStatus,omitempty" json:"refundStatus,omitempty"` // e.g., requested, processed, failed
	ErrorMessage string `bson:"errorMessage,omitempty" json:"errorMessage,omitempty"` // message if failed
	ErrorCode    string `bson:"errorCode,omitempty" json:"errorCode,omitempty"`       // code from gateway (optional)

	IsDeleted bool      `bson:"isDeleted" json:"isDeleted"` // soft-delete support
	CreatedAt time.Time `bson:"createdAt" json:"createdAt"`
	UpdatedAt time.Time `bson:"updatedAt" json:"updatedAt"`
}
