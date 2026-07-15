package handlers

import (
	"context"
	"fmt"
	model "fudr/model/coupon"
	"log/slog"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type CouponClient struct {
	Client *mongo.Collection
}

func (c CouponClient) CreateCoupon(coupon model.CouponModel) (string, error) {

	result, err := c.Client.InsertOne(context.Background(), coupon)
	if err != nil {
		return "", err
	}

	return result.InsertedID.(primitive.ObjectID).Hex(), nil
}

func (c CouponClient) GetCouponByID(id string) (model.CouponModel, error) {

	couponId, err := primitive.ObjectIDFromHex(id)

	if err != nil {

		return model.CouponModel{}, err
	}

	var coupon model.CouponModel
	filter := bson.D{{Key: "_id", Value: couponId}}
	err = c.Client.FindOne(context.Background(), filter).Decode(&coupon)

	if err == mongo.ErrNoDocuments {
		return model.CouponModel{}, fmt.Errorf("coupon does not exist")
	} else if err != nil {
		return model.CouponModel{}, err
	}

	return coupon, nil
}

func (c CouponClient) GetAllCoupons() ([]model.CouponModel, error) {

	cursor, err := c.Client.Find(context.Background(), bson.D{})

	if err != nil {
		return []model.CouponModel{}, err
	}

	defer cursor.Close(context.Background())
	var coupons []model.CouponModel
	for cursor.Next(context.Background()) {

		var coupon model.CouponModel
		err := cursor.Decode(&coupon)

		if err != nil {

			slog.Error("error decoding coupon", slog.String("error", err.Error()))
			continue
		}
		coupons = append(coupons, coupon)
	}
	return coupons, err
}

func (c CouponClient) UpdateCouponByID(id string, model model.CouponModel) (bool, error) {

	couponId, err := primitive.ObjectIDFromHex(id)

	if err != nil {
		return false, err
	}

	filter := bson.D{{Key: "_id", Value: couponId}}
	updateStmt := bson.D{{Key: "$set", Value: bson.D{
		{Key: "code", Value: model.Code},
		{Key: "discountValue", Value: model.DiscountValue},
		{Key: "discountUnit", Value: model.DiscountUnit},
		{Key: "validFrom", Value: model.ValidFrom},
		{Key: "validUntil", Value: model.ValidUntil},
		{Key: "maxUsage", Value: model.MaxUsage},
	}}}

	result, err := c.Client.UpdateOne(context.Background(), filter, updateStmt)
	if err != nil {
		return false, err
	}
	return result.ModifiedCount > 0, nil

}

func (c CouponClient) DeleteCouponByID(id string) (bool, error) {

	couponID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return false, fmt.Errorf("invalid ID")
	}

	filter := bson.D{{Key: "_id", Value: couponID}}
	result, err := c.Client.DeleteOne(context.Background(), filter)
	if err != nil {
		return false, err
	}

	return result.DeletedCount > 0, nil
}

func (c CouponClient) DeleteAllCoupons() (int, error) {

	result, err := c.Client.DeleteMany(context.Background(), bson.D{})
	if err != nil {
		return 0, err
	}

	return int(result.DeletedCount), nil
}

func (c CouponClient) GetCouponsByDateRange(startDate, endDate string) ([]model.CouponModel, error) {

	filter := bson.D{
		{Key: "validFrom", Value: bson.D{{Key: "$gte", Value: startDate}}},
		{Key: "validUntil", Value: bson.D{{Key: "$lte", Value: endDate}}},
	}

	cursor, err := c.Client.Find(context.Background(), filter)
	if err != nil {
		return []model.CouponModel{}, err
	}

	defer cursor.Close(context.Background())
	var coupons []model.CouponModel
	for cursor.Next(context.Background()) {

		var coupon model.CouponModel
		err := cursor.Decode(&coupon)

		if err != nil {
			slog.Error("Error decoding coupon", slog.String("error", err.Error()))
			continue
		}
		coupons = append(coupons, coupon)
	}

	return coupons, nil
}
