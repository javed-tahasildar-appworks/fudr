package handlers

import (
	"context"
	"fmt"
	model "fudr/model/review"
	userNdishInterface "fudr/repository/interfaces"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type ReviewClient struct {
	Client     *mongo.Collection
	UserClient userNdishInterface.UserInterface
	DishClient userNdishInterface.DishInterface
}

func (c ReviewClient) CreateReview(review model.ReviewModel) (string, error) {

	result, err := c.Client.InsertOne(context.Background(), review)

	if err != nil {
		return "", err
	}

	return result.InsertedID.(primitive.ObjectID).Hex(), nil
}

func (c ReviewClient) GetReviewByID(id string) (map[string]interface{}, error) {

	reviewID, err := primitive.ObjectIDFromHex(id)

	if err != nil {
		return nil, fmt.Errorf("invalid ID")
	}

	var review model.ReviewModel
	filter := bson.D{{Key: "_id", Value: reviewID}}

	err = c.Client.FindOne(context.Background(), filter).Decode(&review)

	if err == mongo.ErrNoDocuments {
		return nil, fmt.Errorf("review does not exist")
	} else if err != nil {
		return nil, err
	}

	if c.UserClient == nil || c.DishClient == nil {
		return nil, fmt.Errorf("internal service configuration error")
	}

	user, err := c.UserClient.GetUserByID(review.UserID.Hex())
	if err != nil {
		return nil, fmt.Errorf("user does not exist")
	}

	dish, err := c.DishClient.GetDishByID(review.DishID.Hex())
	if err != nil {
		return nil, fmt.Errorf("dish does not exist")
	}

	//	return review, nil
	return map[string]interface{}{
		"review": review,
		"user":   user,
		"dish":   dish,
	}, nil
}

func (c ReviewClient) GetReviewsByDishID(id string) ([]map[string]interface{}, error) {

	dishID, err := primitive.ObjectIDFromHex(id)

	if err != nil {
		return nil, fmt.Errorf("invalid ID")
	}

	var reviews []model.ReviewModel
	filter := bson.D{{Key: "dishId", Value: dishID}}

	cursor, err := c.Client.Find(context.Background(), filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	for cursor.Next(context.Background()) {
		var review model.ReviewModel
		if err := cursor.Decode(&review); err != nil {
			return nil, err
		}
		print("Review found: ", review.Comment)
		reviews = append(reviews, review)
	}

	if len(reviews) == 0 {
		return nil, fmt.Errorf("no reviews found for this dish")
	}

	if c.UserClient == nil || c.DishClient == nil {
		return nil, fmt.Errorf("internal service configuration error")
	}

	var response []map[string]interface{}

	// 3. Get dish info once (since it's the same for all reviews)
	dish, err := c.DishClient.GetDishByID(id)
	if err != nil {
		return nil, fmt.Errorf("dish does not exist")
	}

	for _, review := range reviews {
		user, err := c.UserClient.GetUserByID(review.UserID.Hex())
		if err != nil {
			// You might want to handle this differently - maybe skip this review or use a placeholder
			return nil, fmt.Errorf("user does not exist for review %s", review.ID.Hex())
		}

		response = append(response, map[string]interface{}{
			"review": review,
			"user":   user,
			"dish":   dish,
		})
	}

	return response, nil
}

func (c ReviewClient) GetAllReviews() ([]model.ReviewModel, error) {

	cursor, err := c.Client.Find(context.Background(), bson.D{})
	if err != nil {
		return []model.ReviewModel{}, nil
	}

	defer cursor.Close(context.Background())
	var reviews []model.ReviewModel
	for cursor.Next(context.Background()) {
		var review model.ReviewModel
		err := cursor.Decode(&review)

		if err != nil {

			slog.Error("Error decoding review", slog.String("error", err.Error()))
			continue
		}
		reviews = append(reviews, review)
	}

	return reviews, nil
}

func (c ReviewClient) UpdateReviewByID(id string, review model.ReviewModel) (bool, error) {

	reviewID, err := primitive.ObjectIDFromHex(id)

	if err != nil {
		return false, fmt.Errorf("invalid ID")
	}

	filter := bson.D{{Key: "_id", Value: reviewID}}
	updateStmt := bson.D{{Key: "$set", Value: bson.D{
		{Key: "rating", Value: review.Rating},
		{Key: "comment", Value: review.Comment},
	}}}

	result, err := c.Client.UpdateOne(context.Background(), filter, updateStmt)
	if err != nil {
		return false, err
	}

	return result.ModifiedCount > 0, nil
}

func (c ReviewClient) DeleteReviewByID(id string) (bool, error) {

	reviewID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return false, fmt.Errorf("invalid ID")
	}

	filter := bson.D{{Key: "_id", Value: reviewID}}
	result, err := c.Client.DeleteOne(context.Background(), filter)
	if err != nil {
		return false, err
	}

	return result.DeletedCount > 0, nil
}

func (c ReviewClient) DeleteAllReviews() (int, error) {

	result, err := c.Client.DeleteMany(context.Background(), bson.D{})
	if err != nil {
		return 0, err
	}

	return int(result.DeletedCount), nil
}

func (c ReviewClient) GetReviewsByDateRange(startDate string, endDate string) ([]model.ReviewModel, error) {
	// 1. Parse date strings
	fromDate, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return nil, fmt.Errorf("invalid start date format. expected YYYY-MM-DD")
	}

	toDate, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return nil, fmt.Errorf("invalid end date format. expected YYYY-MM-DD")
	}
	toDate = toDate.AddDate(0, 0, 1) // make it inclusive

	// 2. Build filter
	filter := bson.D{
		{Key: "createdAt", Value: bson.D{
			{Key: "$gte", Value: fromDate},
			{Key: "$lt", Value: toDate},
		}},
	}

	// 3. Query MongoDB
	cursor, err := c.Client.Find(context.Background(), filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	// 4. Decode results
	var reviews []model.ReviewModel
	for cursor.Next(context.Background()) {
		var review model.ReviewModel
		if err := cursor.Decode(&review); err != nil {
			return nil, err
		}
		reviews = append(reviews, review)
	}

	// 5. Check cursor error
	if err := cursor.Err(); err != nil {
		return nil, err
	}

	return reviews, nil
}
