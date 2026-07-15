package handlers

import (
	"context"
	"fmt"
	model "fudr/model/user"
	"log/slog"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type UserClient struct {
	Client *mongo.Collection
}

func (c UserClient) CreateUser(user model.UserModel) (string, error) {

	result, err := c.Client.InsertOne(context.Background(), user)

	if err != nil {
		return "", err
	}

	return result.InsertedID.(primitive.ObjectID).Hex(), nil
}

func (c UserClient) GetUserByID(id string) (model.UserModel, error) {

	userID, err := primitive.ObjectIDFromHex(id)

	if err != nil {
		return model.UserModel{}, fmt.Errorf("invalid ID")
	}

	var user model.UserModel
	filter := bson.D{{Key: "_id", Value: userID}}

	err = c.Client.FindOne(context.Background(), filter).Decode(&user)

	if err == mongo.ErrNoDocuments {
		return model.UserModel{}, fmt.Errorf("user does not exist")
	} else if err != nil {
		return model.UserModel{}, err
	}

	return user, nil
}

func (c UserClient) GetAllUsers() ([]model.UserModel, error) {

	cursor, err := c.Client.Find(context.Background(), bson.D{})
	if err != nil {
		return []model.UserModel{}, nil
	}

	defer cursor.Close(context.Background())
	var users []model.UserModel
	for cursor.Next(context.Background()) {
		var user model.UserModel
		err := cursor.Decode(&user)

		if err != nil {

			slog.Error("Error decoding user", slog.String("error", err.Error()))
			continue
		}
		users = append(users, user)
	}

	return users, nil
}

func (c UserClient) UpdateUserByID(id string, user model.UserModel) (bool, error) {

	userID, err := primitive.ObjectIDFromHex(id)

	if err != nil {
		return false, fmt.Errorf("invalid ID")
	}

	filter := bson.D{{Key: "_id", Value: userID}}
	updateStmt := bson.D{{Key: "$set", Value: bson.D{
		{Key: "firstName", Value: user.FirstName},
		{Key: "lastName", Value: user.LastName},
		{Key: "email", Value: user.Email},
		{Key: "passwordHash", Value: user.PasswordHash},
		{Key: "role", Value: user.Role},
		{Key: "emailVerified", Value: user.EmailVerified},
		{Key: "phone", Value: user.Phone},
		{Key: "loyaltyPoints", Value: user.LoyaltyPoints},
		{Key: "addresses", Value: user.Addresses},
	}}}

	result, err := c.Client.UpdateOne(context.Background(), filter, updateStmt)
	if err != nil {
		return false, err
	}

	return result.ModifiedCount > 0, nil
}

func (c UserClient) DeleteUserByID(id string) (bool, error) {

	userID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return false, fmt.Errorf("invalid ID")
	}

	filter := bson.D{{Key: "_id", Value: userID}}
	result, err := c.Client.DeleteOne(context.Background(), filter)
	if err != nil {
		return false, err
	}

	return result.DeletedCount > 0, nil
}

func (c UserClient) DeleteAllUsers() (int, error) {

	result, err := c.Client.DeleteMany(context.Background(), bson.D{})
	if err != nil {
		return 0, err
	}

	return int(result.DeletedCount), nil
}
