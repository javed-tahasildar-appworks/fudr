package routes

import (
	handler "fudr/repository/handlers"
	couponService "fudr/usecase/coupon"
	dishService "fudr/usecase/dish"
	reviewService "fudr/usecase/review"
	userService "fudr/usecase/user"
	"net/http"
	"os"

	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
	"go.mongodb.org/mongo-driver/mongo"
)

func SetupRoutes(client *mongo.Client) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.SetHeader("Content-Type", "application/json"))

	usersCollection := client.Database(os.Getenv("MONGO_DBNAME")).Collection(os.Getenv("MONGO_COLLECTION_USERS"))
	dishesCollection := client.Database(os.Getenv("MONGO_DBNAME")).Collection(os.Getenv("MONGO_COLLECTION_DISHES"))
	reviewsCollection := client.Database(os.Getenv("MONGO_DBNAME")).Collection(os.Getenv("MONGO_COLLECTION_REVIEWS"))
	couponsCollection := client.Database(os.Getenv("MONGO_DBNAME")).Collection(os.Getenv("MONGO_COLLECTION_COUPONS"))

	userService := userService.UserService{
		DBClient: handler.UserClient{Client: usersCollection},
	}

	dishService := dishService.DishService{
		DBClient: handler.DishClient{Client: dishesCollection},
	}

	reviewService := reviewService.ReviewService{
		DBClient: handler.ReviewClient{
			Client:     reviewsCollection,
			UserClient: handler.UserClient{Client: usersCollection},
			DishClient: handler.DishClient{Client: dishesCollection},
		},
		UserDBClient: handler.UserClient{Client: usersCollection},
		DishDBClient: handler.DishClient{Client: dishesCollection},
	}

	couponsService := couponService.CouponService{
		DBClient: handler.CouponClient{Client: couponsCollection},
	}

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("Server is healthy!"))
		})
		//	Users
		r.Post("/users", userService.CreateUser)
		r.Get("/users/{id}", userService.GetUserByID)
		r.Get("/users", userService.GetAllUsers)
		r.Put("/users/{id}", userService.UpdateUserByID)
		r.Delete("/users/{id}", userService.DeleteUserByID)
		r.Delete("/users", userService.DeleteAllUsers)

		//	Dishes
		r.Post("/dishes", dishService.CreateDish)
		r.Get("/dishes/id/{id}", dishService.GetDishByID)
		r.Get("/dishes/category/{category}", dishService.GetDishsByCategory)
		r.Get("/dishes", dishService.GetAllDishes)
		r.Put("/dishes/{id}", dishService.UpdateDishByID)
		r.Delete("/dishes/{id}", dishService.DeleteDishByID)
		r.Delete("/dishes", dishService.DeleteAllDishes)
		r.Get("/dishes/", dishService.GetDishesByDateRange)

		//	Reviews
		r.Post("/reviews", reviewService.CreateReview)
		r.Get("/reviews/{id}", reviewService.GetReviewByID)
		r.Get("/reviews/dish/{id}", reviewService.GetReviewsByDishID)
		r.Get("/reviews", reviewService.GetAllReviews)
		r.Put("/reviews/{id}", reviewService.UpdateReviewByID)
		r.Delete("/reviews/{id}", reviewService.DeleteReviewByID)
		r.Delete("/reviews", reviewService.DeleteAllReviews)
		r.Get("/reviews/date-range", reviewService.GetReviewsByDateRange)

		// Coupons
		r.Post("/coupons", couponsService.CreateCoupon)
		r.Get("/coupons/{id}", couponsService.GetCouponByID)
		r.Get("/coupons", couponsService.GetAllCoupons)
		r.Put("/coupons/{id}", couponsService.UpdateCouponByID)
		r.Delete("/coupons/{id}", couponsService.DeleteCouponByID)
		r.Delete("/coupons", couponsService.DeleteAllCoupons)
		r.Get("/coupons/date-range", couponsService.GetCouponsByDateRange)
	})

	return r
}
