package coupon

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CouponModel struct {
	ID            primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	Code          string             `bson:"code" json:"code"`                   // e.g. "SOAP30OFF"
	DiscountValue float64            `bson:"discountValue" json:"discountValue"` // e.g. 30
	DiscountUnit  string             `bson:"discountUnit" json:"discountUnit"`   // "PERCENT" or "FLAT"
	ValidFrom     time.Time          `bson:"validFrom" json:"validFrom"`         // start date
	ValidUntil    time.Time          `bson:"validUntil" json:"validUntil"`       // end date
	MaxUsage      int                `bson:"maxUsage" json:"maxUsage"`           // total number of times this coupon can be used
}
