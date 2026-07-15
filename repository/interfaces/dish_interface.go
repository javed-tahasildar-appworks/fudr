package interfaces

import model "fudr/model/dish"

type DishInterface interface {
	CreateDish(model.DishModel) (string, error)           // returns dish ID or error
	GetDishByID(string) (model.DishModel, error)          // returns dish details or error
	GetDishsByCategory(string) ([]model.DishModel, error) // returns dishes of a specific type or error
	GetAllDishes() ([]model.DishModel, error)             // returns all dishes or error
	UpdateDishByID(string, model.DishModel) (bool, error) // returns true if updated successfully, false otherwise
	DeleteDishByID(string) (bool, error)                  // returns true if deleted successfully, false otherwise
	DeleteAllDishes() (int, error)                        // returns true if all dishes deleted successfully, false otherwise
	// Get Dishes based on the date range
	GetDishesByDateRange(startDate string, endDate string) ([]model.DishModel, error) // returns dishes within the specified date range or error
}
