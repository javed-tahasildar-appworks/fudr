package interfaces

import model "fudr/model/review"

type ReviewInterface interface {
	CreateReview(model.ReviewModel) (string, error) // based on true or false show review created or not
	GetReviewByID(id string) (map[string]interface{}, error)
	GetReviewsByDishID(id string) ([]map[string]interface{}, error) // returns all reviews for a specific dish
	GetAllReviews() ([]model.ReviewModel, error)
	UpdateReviewByID(string, model.ReviewModel) (bool, error) // based on true or false show review created or not
	DeleteReviewByID(string) (bool, error)
	DeleteAllReviews() (int, error)

	// Get Reviews based on the date range
	GetReviewsByDateRange(startDate string, endDate string) ([]model.ReviewModel, error) // returns reviews within the specified date range or error

}
