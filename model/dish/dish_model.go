package dish

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type DishModel struct {
	ID             primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	Name           string             `bson:"name" json:"name"`
	Description    string             `bson:"description" json:"description"`
	Category       string             `bson:"category" json:"category"`
	Type           string             `bson:"type" json:"type"`
	Price          float64            `bson:"price" json:"price"`
	InventoryCount int                `bson:"inventoryCount" json:"inventoryCount"`
	ImageURL       string             `bson:"imageUrl" json:"imageUrl"`
	AvgRating      float64            `bson:"avgRating" json:"avgRating"`
	RatingCount    int                `bson:"ratingCount" json:"ratingCount"`
	CreatedAt      primitive.DateTime `bson:"createdAt,omitempty" json:"createdAt,omitempty"`
}
