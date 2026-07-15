package handlers

import (
	"context"
	"fmt"
	model "fudr/model/dish"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type DishClient struct {
	Client *mongo.Collection
}

func (c DishClient) CreateDish(dish model.DishModel) (string, error) {

	result, err := c.Client.InsertOne(context.Background(), dish)

	if err != nil {
		return "", err
	}

	return result.InsertedID.(primitive.ObjectID).Hex(), nil
}

func (c DishClient) GetDishByID(id string) (model.DishModel, error) {

	dishID, err := primitive.ObjectIDFromHex(id)

	if err != nil {
		return model.DishModel{}, fmt.Errorf("invalid ID")
	}

	var dish model.DishModel
	filter := bson.D{{Key: "_id", Value: dishID}}

	err = c.Client.FindOne(context.Background(), filter).Decode(&dish)

	if err == mongo.ErrNoDocuments {
		return model.DishModel{}, fmt.Errorf("dish does not exist")
	} else if err != nil {
		return model.DishModel{}, err
	}

	return dish, nil
}

func (c DishClient) GetDishsByCategory(dishType string) ([]model.DishModel, error) {

	filter := bson.D{{Key: "category", Value: dishType}}

	cursor, err := c.Client.Find(context.Background(), filter)

	if err != nil {
		return []model.DishModel{}, nil
	}

	var dishes []model.DishModel
	for cursor.Next(context.Background()) {

		var dish model.DishModel
		err := cursor.Decode(&dish)

		if err != nil {

			slog.Error("Error decoding dish", slog.String("error", err.Error()))
			continue
		}
		dishes = append(dishes, dish)

	}

	return dishes, nil
}

func (c DishClient) GetAllDishes() ([]model.DishModel, error) {

	cursor, err := c.Client.Find(context.Background(), bson.D{})
	if err != nil {
		return []model.DishModel{}, nil
	}

	defer cursor.Close(context.Background())
	var dishes []model.DishModel
	for cursor.Next(context.Background()) {
		var dish model.DishModel
		err := cursor.Decode(&dish)

		if err != nil {

			slog.Error("Error decoding dish", slog.String("error", err.Error()))
			continue
		}
		dishes = append(dishes, dish)
	}

	return dishes, nil
}

func (c DishClient) UpdateDishByID(id string, dish model.DishModel) (bool, error) {

	dishID, err := primitive.ObjectIDFromHex(id)

	if err != nil {
		return false, fmt.Errorf("invalid ID")
	}

	filter := bson.D{{Key: "_id", Value: dishID}}
	updateStmt := bson.D{{Key: "$set", Value: bson.D{
		{Key: "name", Value: dish.Name},
		{Key: "description", Value: dish.Description},
		{Key: "category", Value: dish.Category},
		{Key: "type", Value: dish.Type},
		{Key: "price", Value: dish.Price},
		{Key: "inventoryCount", Value: dish.InventoryCount},
		{Key: "imageUrl", Value: dish.ImageURL},
		{Key: "avgRating", Value: dish.AvgRating},
		{Key: "ratingCount", Value: dish.RatingCount},
	}}}

	result, err := c.Client.UpdateOne(context.Background(), filter, updateStmt)
	if err != nil {
		return false, err
	}

	return result.ModifiedCount > 0, nil
}

func (c DishClient) DeleteDishByID(id string) (bool, error) {

	dishID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return false, fmt.Errorf("invalid ID")
	}

	filter := bson.D{{Key: "_id", Value: dishID}}
	result, err := c.Client.DeleteOne(context.Background(), filter)
	if err != nil {
		return false, err
	}

	return result.DeletedCount > 0, nil
}

func (c DishClient) DeleteAllDishes() (int, error) {

	result, err := c.Client.DeleteMany(context.Background(), bson.D{})
	if err != nil {
		return 0, err
	}

	return int(result.DeletedCount), nil
}

func (c DishClient) GetDishesByDateRange(startDateStr, endDateStr string) ([]model.DishModel, error) {
	// Parse input dates (ISO format recommended: "2006-01-02T15:04:05Z07:00")
	startDate, err := time.Parse(time.RFC3339, startDateStr)
	if err != nil {
		return nil, fmt.Errorf("invalid start date format: %v", err)
	}

	endDate, err := time.Parse(time.RFC3339, endDateStr)
	if err != nil {
		return nil, fmt.Errorf("invalid end date format: %v", err)
	}

	// Mongo date range filter
	filter := bson.M{
		"createdAt": bson.M{
			"$gte": primitive.NewDateTimeFromTime(startDate),
			"$lte": primitive.NewDateTimeFromTime(endDate),
		},
	}

	cursor, err := c.Client.Find(context.Background(), filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var dishes []model.DishModel
	for cursor.Next(context.Background()) {
		var dish model.DishModel
		if err := cursor.Decode(&dish); err != nil {
			slog.Error("Error decoding dish in date range", slog.String("error", err.Error()))
			continue
		}
		dishes = append(dishes, dish)
	}

	return dishes, nil
}
