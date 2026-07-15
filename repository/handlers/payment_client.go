package handlers

import (
	"context"
	"fmt"
	model "fudr/model/payment"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type PaymentClient struct {
	Client *mongo.Collection
}

func (c PaymentClient) CreatePayment(payment model.PaymentModel) (string, error) {

	result, err := c.Client.InsertOne(context.Background(), payment)

	if err != nil {
		return "", err
	}

	return result.InsertedID.(primitive.ObjectID).Hex(), nil
}

func (c PaymentClient) GetPaymentByID(id string) (model.PaymentModel, error) {

	paymentID, err := primitive.ObjectIDFromHex(id)

	if err != nil {
		return model.PaymentModel{}, fmt.Errorf("invalid ID")
	}

	var payment model.PaymentModel
	filter := bson.D{{Key: "_id", Value: paymentID}}

	err = c.Client.FindOne(context.Background(), filter).Decode(&payment)

	if err == mongo.ErrNoDocuments {
		return model.PaymentModel{}, fmt.Errorf("payment does not exist!")
	} else if err != nil {
		return model.PaymentModel{}, err
	}

	return payment, nil
}

func (c PaymentClient) GetAllPayments() ([]model.PaymentModel, error) {

	cursor, err := c.Client.Find(context.Background(), bson.D{})
	if err != nil {
		return []model.PaymentModel{}, nil
	}

	defer cursor.Close(context.Background())
	var payments []model.PaymentModel
	for cursor.Next(context.Background()) {
		var payment model.PaymentModel
		err := cursor.Decode(&payment)

		if err != nil {

			slog.Error("error decoding payment", slog.String("error", err.Error()))
			continue
		}
		payments = append(payments, payment)
	}

	return payments, nil
}

func (c PaymentClient) UpdatePaymentByID(id string, payment model.PaymentModel) (bool, error) {

	paymentID, err := primitive.ObjectIDFromHex(id)

	if err != nil {
		return false, fmt.Errorf("invalid ID")
	}

	filter := bson.D{{Key: "_id", Value: paymentID}}
	updateStmt := bson.D{{Key: "$set", Value: bson.D{
		{Key: "status", Value: payment.Status},
		{Key: "paymentMethod", Value: payment.PaymentMethod},
		{Key: "transactionId", Value: payment.TransactionID},
		{Key: "refundStatus", Value: payment.RefundStatus},
	}}}

	result, err := c.Client.UpdateOne(context.Background(), filter, updateStmt)
	if err != nil {
		return false, err
	}

	return result.ModifiedCount > 0, nil
}

func (c PaymentClient) DeletePaymentByID(id string) (bool, error) {

	paymentID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return false, fmt.Errorf("invalid ID")
	}

	filter := bson.D{{Key: "_id", Value: paymentID}}
	result, err := c.Client.DeleteOne(context.Background(), filter)
	if err != nil {
		return false, err
	}

	return result.DeletedCount > 0, nil
}

func (c PaymentClient) DeleteAllPayments() (int, error) {

	result, err := c.Client.DeleteMany(context.Background(), bson.D{})
	if err != nil {
		return 0, err
	}

	return int(result.DeletedCount), nil
}

func (c PaymentClient) GetPaymentsByDateRange(startDate string, endDate string) ([]model.PaymentModel, error) {
	// Parse input date strings to time.Time
	fromDate, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return nil, fmt.Errorf("invalid start date format. Expected YYYY-MM-DD")
	}

	toDate, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return nil, fmt.Errorf("invalid end date format. Expected YYYY-MM-DD")
	}

	// Make end date inclusive by adding 1 day and using $lt
	toDate = toDate.AddDate(0, 0, 1)

	// MongoDB filter on createdAt field
	filter := bson.D{
		{Key: "createdAt", Value: bson.D{
			{Key: "$gte", Value: fromDate},
			{Key: "$lt", Value: toDate},
		}},
	}

	// Execute the query
	cursor, err := c.Client.Find(context.Background(), filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var payments []model.PaymentModel

	// Decode documents into slice
	for cursor.Next(context.Background()) {
		var payment model.PaymentModel
		if err := cursor.Decode(&payment); err != nil {
			slog.Error("error decoding payment", slog.String("error", err.Error()))
			continue
		}
		payments = append(payments, payment)
	}

	// Check for errors from the cursor itself
	if err := cursor.Err(); err != nil {
		return nil, err
	}

	return payments, nil
}
