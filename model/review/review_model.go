package review

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ReviewModel struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	UserID    primitive.ObjectID `bson:"userId" json:"userId"`
	DishID    primitive.ObjectID `bson:"dishId" json:"dishId"`
	Rating    float64            `bson:"rating" json:"rating"`       // e.g., 4.5
	Comment   string             `bson:"comment" json:"comment"`     // optional user comment
	CreatedAt time.Time          `bson:"createdAt" json:"createdAt"` // ISODate timestamp
}
