package user

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Address struct {
	Country string `bson:"country" json:"country"`
	Street1 string `bson:"street1" json:"street1"`
	Street2 string `bson:"street2" json:"street2"`
	City    string `bson:"city" json:"city"`
	State   string `bson:"state" json:"state"`
	Zip     string `bson:"zip" json:"zip"`
}

type UserModel struct {
	ID            primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	FirstName     string             `bson:"firstName" json:"firstName"`
	LastName      string             `bson:"lastName" json:"lastName"`
	Email         string             `bson:"email" json:"email"`
	PasswordHash  string             `bson:"passwordHash" json:"-"`
	Role          string             `bson:"role" json:"role"` // "customer", "admin", "delivery"
	EmailVerified bool               `bson:"emailVerified" json:"emailVerified"`
	Phone         string             `bson:"phone" json:"phone"`
	LoyaltyPoints int                `bson:"loyaltyPoints" json:"loyaltyPoints"`
	Addresses     []Address          `bson:"addresses" json:"addresses"`
}
