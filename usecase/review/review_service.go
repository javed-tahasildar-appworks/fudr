package review

import (
	"encoding/json"
	"fudr/dto"
	model "fudr/model/review"
	dishInterface "fudr/repository/interfaces"
	reviewInterface "fudr/repository/interfaces"
	userInterface "fudr/repository/interfaces"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ReviewService struct {
	DBClient     reviewInterface.ReviewInterface
	UserDBClient userInterface.UserInterface
	DishDBClient dishInterface.DishInterface
}

func (srv ReviewService) CreateReview(w http.ResponseWriter, r *http.Request) {

	res := dto.ReviewResponse{}

	var reviewReq dto.ReviewRequest
	err := json.NewDecoder(r.Body).Decode(&reviewReq)
	if err != nil {
		slog.Error(err.Error())
		res.Error = "Invalid request body"
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(res)
		return
	}

	// ✅ Convert UserID string to ObjectID
	userID, err := primitive.ObjectIDFromHex(reviewReq.UserID)
	if err != nil {
		slog.Error("Invalid user ID: " + err.Error())
		res.Error = "Invalid user ID"
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(res)
		return
	}

	// ✅ Convert DishID string to ObjectID
	dishID, err := primitive.ObjectIDFromHex(reviewReq.DishID)
	if err != nil {
		slog.Error("Invalid dish ID: " + err.Error())
		res.Error = "Invalid dish ID"
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(res)
		return
	}

	review := model.ReviewModel{
		UserID:    userID,
		DishID:    dishID,
		Rating:    reviewReq.Rating,
		Comment:   reviewReq.Comment,
		CreatedAt: time.Now(),
	}

	result, err := srv.DBClient.CreateReview(review)
	if err != nil {
		slog.Error(err.Error())
		res.Error = "Error while inserting review in db"
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(res)
		return
	}

	slog.Info("Review created successfully", slog.String("_id", result))
	res.Data = result
	json.NewEncoder(w).Encode(res)
}

func (srv ReviewService) GetReviewByID(w http.ResponseWriter, r *http.Request) {
	res := dto.ReviewResponse{}

	id := chi.URLParam(r, "id")
	if id == "" {
		slog.Error("ID is required")
		res.Error = "ID is required"
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(res)
		return
	}

	reviewData, err := srv.DBClient.GetReviewByID(id)
	if err != nil {
		slog.Error(err.Error())

		switch err.Error() {
		case "invalid ID":
			res.Error = "Invalid ID format"
			w.WriteHeader(http.StatusBadRequest)
		case "review does not exist":
			res.Error = "Review does not exist"
			w.WriteHeader(http.StatusNotFound)
		case "user not found":
			res.Error = "User not found"
			w.WriteHeader(http.StatusNotFound)
		case "dish not found":
			res.Error = "Dish not found"
			w.WriteHeader(http.StatusNotFound)
		default:
			res.Error = "Internal server error"
			w.WriteHeader(http.StatusInternalServerError)
		}

		_ = json.NewEncoder(w).Encode(res)
		return
	}

	slog.Info("Review fetched successfully")
	res.Data = reviewData
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(res)
}

func (srv ReviewService) GetReviewsByDishID(w http.ResponseWriter, r *http.Request) {

	res := dto.ReviewResponse{}

	dishID := chi.URLParam(r, "id")
	if dishID == "" {
		slog.Error("Dish ID is required")
		res.Error = "Dish ID is required"
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(res)
		return
	}

	reviews, err := srv.DBClient.GetReviewsByDishID(dishID)
	if err != nil {
		slog.Error(err.Error())
		res.Error = "Error while fetching reviews from db"
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(res)
		return
	}

	if reviews == nil {
		reviews = []map[string]interface{}{}
	}

	slog.Info("Reviews fetched successfully for Dish ID", slog.String("dishID", dishID))
	res.Data = reviews
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

func (srv ReviewService) GetAllReviews(w http.ResponseWriter, r *http.Request) {

	res := dto.ReviewResponse{}

	reviews, err := srv.DBClient.GetAllReviews()

	if err != nil {
		slog.Error(err.Error())
		res.Error = "Error while fetching reviews from db"
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(res)
		return
	}

	// Ensure empty slice instead of null
	if reviews == nil {
		reviews = []model.ReviewModel{}
	}

	slog.Info("Reviews fetched successfully")
	res.Data = reviews
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)

}

func (srv ReviewService) UpdateReviewByID(w http.ResponseWriter, r *http.Request) {

	res := dto.ReviewResponse{}

	id := chi.URLParam(r, "id")
	if id == "" {
		slog.Error("id is required")
		res.Error = "id is required"
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(res)
		return
	}

	var reviewReq dto.ReviewRequest
	err := json.NewDecoder(r.Body).Decode(&reviewReq)
	if err != nil {
		slog.Error(err.Error())
		res.Error = "invalid request body"
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(res)
		return
	}

	review := model.ReviewModel{
		Rating:  reviewReq.Rating,
		Comment: reviewReq.Comment,
	}

	result, err := srv.DBClient.UpdateReviewByID(id, review)

	if err != nil {
		slog.Error(err.Error())
		if err.Error() == "invalid ID" {
			res.Error = "Invalid ID format"
			w.WriteHeader(http.StatusBadRequest)
		} else if err.Error() == "Record does not exist" {
			res.Error = "Review not found"
			w.WriteHeader(http.StatusNotFound)
		} else {
			res.Error = "Error while updating review in db"
			w.WriteHeader(http.StatusInternalServerError)
		}
		json.NewEncoder(w).Encode(res)
		return
	}
	slog.Info("Review updated successfully", slog.Bool("ModifiedCount", result))
	res.Data = result
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

func (srv ReviewService) DeleteReviewByID(w http.ResponseWriter, r *http.Request) {

	res := dto.ReviewResponse{}

	id := chi.URLParam(r, "id")
	if id == "" {
		slog.Error("ID is required")
		res.Error = "ID is required"
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(res)
		return
	}

	result, err := srv.DBClient.DeleteReviewByID(id)

	if err != nil {
		slog.Error(err.Error())
		if err.Error() == "invalid ID" {
			res.Error = "Invalid ID format"
			w.WriteHeader(http.StatusBadRequest)
		} else if err.Error() == "Record does not exist" {
			res.Error = "Review not found"
			w.WriteHeader(http.StatusNotFound)
		} else {
			res.Error = "Error while deleting review from db"
			w.WriteHeader(http.StatusInternalServerError)
		}
		json.NewEncoder(w).Encode(res)
		return
	}
	slog.Info("Review deleted successfully", slog.Bool("DeletedCount", result))
	res.Data = result
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

func (srv ReviewService) DeleteAllReviews(w http.ResponseWriter, r *http.Request) {

	res := dto.ReviewResponse{}

	result, err := srv.DBClient.DeleteAllReviews()

	if err != nil {
		slog.Error(err.Error())
		res.Error = "Error while deleting reviews from db"
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(res)
		return
	}

	slog.Info("All reviews deleted successfully", slog.Int("DeletedCount", result))
	res.Data = result
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

func (srv ReviewService) GetReviewsByDateRange(w http.ResponseWriter, r *http.Request) {
	res := dto.ReviewResponse{}

	// Extract query parameters
	startDate := r.URL.Query().Get("startDate")
	endDate := r.URL.Query().Get("endDate")

	// Validate input
	if startDate == "" || endDate == "" {
		slog.Error("Both startDate and endDate are required")
		res.Error = "Both startDate and endDate are required in YYYY-MM-DD format"
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(res)
		return
	}

	// Call the repository function
	reviews, err := srv.DBClient.GetReviewsByDateRange(startDate, endDate)
	if err != nil {
		slog.Error("Error fetching reviews by date range", slog.String("error", err.Error()))
		res.Error = err.Error()
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(res)
		return
	}

	// Ensure we return empty array instead of null
	if reviews == nil {
		reviews = []model.ReviewModel{}
	}

	slog.Info("Fetched reviews by date range successfully")
	res.Data = reviews
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}
