package handlers

import (
	"context"
	"fmt"
	model "fudr/model/order"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type OrderClient struct {
	Client *mongo.Collection
}

func (c OrderClient) CreateOrder(order model.OrderModel) (string, error) {

	result, err := c.Client.InsertOne(context.Background(), order)
	if err != nil {
		return "", err
	}
	return result.InsertedID.(primitive.ObjectID).Hex(), nil
}

func (c OrderClient) GetOrdersByID(id string) (model.OrderModel, error) {

	orderID, err := primitive.ObjectIDFromHex(id)

	if err != nil {
		return model.OrderModel{}, fmt.Errorf("invalid ID")
	}

	var order model.OrderModel
	filter := bson.D{{Key: "_id", Value: orderID}}

	err = c.Client.FindOne(context.Background(), filter).Decode(&order)

	if err == mongo.ErrNoDocuments {
		return model.OrderModel{}, fmt.Errorf("order does not exist")
	} else if err != nil {
		return model.OrderModel{}, err
	}

	return order, nil
}

func (c OrderClient) GetAllUsers() ([]model.OrderModel, error) {

	cursor, err := c.Client.Find(context.Background(), bson.D{})
	if err != nil {
		return []model.OrderModel{}, nil
	}

	defer cursor.Close(context.Background())
	var orders []model.OrderModel
	for cursor.Next(context.Background()) {
		var order model.OrderModel
		err := cursor.Decode(&order)

		if err != nil {

			slog.Error("Error decoding user", slog.String("error", err.Error()))
			continue
		}
		orders = append(orders, order)
	}

	return orders, nil
}

func (c OrderClient) UpdateOrderByID(id string, order model.OrderModel) (bool, error) {

	orderID, err := primitive.ObjectIDFromHex(id)

	if err != nil {
		return false, fmt.Errorf("invalid ID")
	}

	filter := bson.D{{Key: "_id", Value: orderID}}
	updateStmt := bson.D{{Key: "$set", Value: bson.D{
		{Key: "items", Value: []model.OrderItem{}},
		{Key: "totalItems", Value: order.TotalItems},
		{Key: "subTotal", Value: order.SubTotal},
		{Key: "tax", Value: order.Tax},
		{Key: "total", Value: order.Total},
		{Key: "status", Value: order.Status},
		{Key: "statusHistory", Value: order.StatusHistory},
		{Key: "delivery", Value: order.Delivery},

		{Key: "paymentId", Value: order.PaymentID},
		{Key: "paymentStatus", Value: order.PaymentStatus},
	}}}

	result, err := c.Client.UpdateOne(context.Background(), filter, updateStmt)
	if err != nil {
		return false, err
	}

	return result.ModifiedCount > 0, nil
}

func (c OrderClient) DeleteOrderByID(id string) (bool, error) {

	orderID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return false, fmt.Errorf("invalid ID")
	}

	filter := bson.D{{Key: "_id", Value: orderID}}
	result, err := c.Client.DeleteOne(context.Background(), filter)
	if err != nil {
		return false, err
	}

	return result.DeletedCount > 0, nil
}

func (c OrderClient) DeleteAllUsers() (int, error) {

	result, err := c.Client.DeleteMany(context.Background(), bson.D{})
	if err != nil {
		return 0, err
	}

	return int(result.DeletedCount), nil
}

func (c OrderClient) GetOrdersByDateRange(startDate string, endDate string) ([]model.OrderModel, error) {
	// Parse the dates from string to time.Time
	start, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return nil, fmt.Errorf("invalid start date format (expected YYYY-MM-DD): %v", err)
	}

	end, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return nil, fmt.Errorf("invalid end date format (expected YYYY-MM-DD): %v", err)
	}

	// Make sure the end time includes the full day (till 23:59:59)
	end = end.Add(23*time.Hour + 59*time.Minute + 59*time.Second)

	// Build the filter
	filter := bson.M{
		"orderDate": bson.M{
			"$gte": start,
			"$lte": end,
		},
	}

	cursor, err := c.Client.Find(context.Background(), filter)
	if err != nil {
		return nil, fmt.Errorf("error finding orders: %v", err)
	}
	defer cursor.Close(context.Background())

	var orders []model.OrderModel
	for cursor.Next(context.Background()) {
		var order model.OrderModel
		if err := cursor.Decode(&order); err != nil {
			slog.Error("Error decoding order", slog.String("error", err.Error()))
			continue
		}
		orders = append(orders, order)
	}

	if err := cursor.Err(); err != nil {
		return nil, fmt.Errorf("cursor error: %v", err)
	}

	return orders, nil
}
