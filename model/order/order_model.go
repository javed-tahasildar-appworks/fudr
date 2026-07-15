package order

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type OrderItem struct {
	DishID   primitive.ObjectID `bson:"dishId" json:"dishId"`
	Name     string             `bson:"name" json:"name"`
	Price    float64            `bson:"price" json:"price"`
	Quantity int                `bson:"quantity" json:"quantity"`
	Subtotal float64            `bson:"subtotal" json:"subtotal"`
}

type OrderStatus struct {
	Status    string    `bson:"status" json:"status"`
	Timestamp time.Time `bson:"timestamp" json:"timestamp"`
}

type DeliveryInfo struct {
	PartnerName       string    `bson:"partnerName" json:"partnerName"`
	TrackingID        string    `bson:"trackingId" json:"trackingId"`
	EstimatedDelivery time.Time `bson:"estimatedDelivery" json:"estimatedDelivery"`
}

type OrderModel struct {
	ID         primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	UserID     primitive.ObjectID `bson:"userId" json:"userId"`
	Items      []OrderItem        `bson:"items" json:"items"`
	TotalItems int                `bson:"totalItems" json:"totalItems"`
	SubTotal   float64            `bson:"subTotal" json:"subTotal"`
	Tax        float64            `bson:"tax" json:"tax"`
	Total      float64            `bson:"total" json:"total"`

	Status        string        `bson:"status" json:"status"`
	StatusHistory []OrderStatus `bson:"statusHistory" json:"statusHistory"`
	OrderDate     time.Time     `bson:"orderDate" json:"orderDate"`
	Delivery      DeliveryInfo  `bson:"delivery" json:"delivery"`

	// Reference to the payment document
	PaymentID primitive.ObjectID `bson:"paymentId,omitempty" json:"paymentId,omitempty"`

	// Optional cache for quick access
	PaymentStatus string `bson:"paymentStatus,omitempty" json:"paymentStatus,omitempty"` // success, failed, pending

	CouponCode string `bson:"couponCode,omitempty" json:"couponCode,omitempty"`

	CreatedAt time.Time `bson:"createdAt" json:"createdAt"`
	UpdatedAt time.Time `bson:"updatedAt" json:"updatedAt"`
	IsDeleted bool      `bson:"isDeleted" json:"isDeleted"`
}
