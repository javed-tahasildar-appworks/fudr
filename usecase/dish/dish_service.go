package dish

import (
	"encoding/json"
	"fudr/dto"
	model "fudr/model/dish"
	dishService "fudr/repository/interfaces"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi"
)

type DishService struct {
	DBClient dishService.DishInterface
}

func (srv DishService) CreateDish(w http.ResponseWriter, r *http.Request) {

	res := dto.DishResponse{}

	var dishReq dto.DishRequest
	err := json.NewDecoder(r.Body).Decode(&dishReq)
	if err != nil {
		slog.Error(err.Error())
		res.Error = "Invalid request body"
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(res)
		return
	}

	dish := model.DishModel{
		Name:           dishReq.Name,
		Description:    dishReq.Description,
		Category:       dishReq.Category,
		Type:           dishReq.Type,
		Price:          dishReq.Price,
		InventoryCount: dishReq.InventoryCount,
		ImageURL:       dishReq.ImageURL,
	}

	result, err := srv.DBClient.CreateDish(dish)
	if err != nil {
		slog.Error(err.Error())
		res.Error = "Error while inserting dish in db"
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(res)
		return
	}

	slog.Info("Dish created successfully", slog.String("_id", result))
	res.Data = result
	json.NewEncoder(w).Encode(res)
}

func (srv DishService) GetDishByID(w http.ResponseWriter, r *http.Request) {

	res := dto.DishResponse{}

	id := chi.URLParam(r, "id")

	if id == "" {
		slog.Error("ID is required")
		res.Error = "ID is required"
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(res)
		return
	}

	dish, err := srv.DBClient.GetDishByID(id)

	if err != nil {
		slog.Error(err.Error())
		if err.Error() == "invalid ID" {
			res.Error = "Invalid ID Format"
			w.WriteHeader(http.StatusBadRequest)
		} else if err.Error() == "dish does not exist" {
			res.Error = "Dish does not exist"
			w.WriteHeader(http.StatusNotFound)
		} else {
			res.Error = "Error while fetching dish from db"
			w.WriteHeader(http.StatusInternalServerError)
		}
		json.NewEncoder(w).Encode(res)
		return
	}
	slog.Info("Dish fetched successfully")
	res.Data = dish
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)

}

func (srv DishService) GetDishsByCategory(w http.ResponseWriter, r *http.Request) {

	res := dto.DishResponse{}

	category := chi.URLParam(r, "category")

	if category == "" {
		slog.Error("Category is required")
		res.Error = "Category is required"
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(res)
		return
	}

	dishes, err := srv.DBClient.GetDishsByCategory(category)

	if err != nil {
		slog.Error(err.Error())
		if err.Error() == "invalid Category" {
			res.Error = "Invalid Category"
			w.WriteHeader(http.StatusBadRequest)
		} else if err.Error() == "category does not exist" {
			res.Error = "Category does not exist"
			w.WriteHeader(http.StatusNotFound)
		} else {
			res.Error = "Error while fetching dishes from db"
			w.WriteHeader(http.StatusInternalServerError)
		}
		json.NewEncoder(w).Encode(res)
		return
	}
	slog.Info("Dishes fetched successfully")
	res.Data = dishes
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

func (srv DishService) GetAllDishes(w http.ResponseWriter, r *http.Request) {

	res := dto.DishResponse{}

	dishes, err := srv.DBClient.GetAllDishes()

	if err != nil {
		slog.Error(err.Error())
		res.Error = "Error while fetching dishes from db"
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(res)
		return
	}

	// Ensure empty slice instead of null
	if dishes == nil {
		dishes = []model.DishModel{}
	}

	slog.Info("Dishes fetched successfully")
	res.Data = dishes
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

func (srv DishService) UpdateDishByID(w http.ResponseWriter, r *http.Request) {

	res := dto.DishResponse{}

	id := chi.URLParam(r, "id")
	if id == "" {
		slog.Error("id is required")
		res.Error = "ID is required"
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(res)
		return
	}

	var dishReq dto.DishRequest
	err := json.NewDecoder(r.Body).Decode(&dishReq)
	if err != nil {
		slog.Error(err.Error())
		res.Error = "invalid request body"
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(res)
		return
	}

	dish := model.DishModel{
		Name:           dishReq.Name,
		Description:    dishReq.Description,
		Category:       dishReq.Category,
		Type:           dishReq.Type,
		Price:          dishReq.Price,
		InventoryCount: dishReq.InventoryCount,
		ImageURL:       dishReq.ImageURL,
	}

	result, err := srv.DBClient.UpdateDishByID(id, dish)

	if err != nil {
		slog.Error(err.Error())
		if err.Error() == "invalid ID" {
			res.Error = "Invalid ID format"
			w.WriteHeader(http.StatusBadRequest)
		} else if err.Error() == "Dish does not exist" {
			res.Error = "Dish not found"
			w.WriteHeader(http.StatusNotFound)
		} else {
			res.Error = "Error while updating dish in db"
			w.WriteHeader(http.StatusInternalServerError)
		}
		json.NewEncoder(w).Encode(res)
		return
	}
	slog.Info("Dish updated successfully", slog.Bool("ModifiedCount", result))
	res.Data = result
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

func (srv DishService) DeleteDishByID(w http.ResponseWriter, r *http.Request) {

	res := dto.DishResponse{}

	id := chi.URLParam(r, "id")
	if id == "" {
		slog.Error("ID is required")
		res.Error = "ID is required"
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(res)
		return
	}

	result, err := srv.DBClient.DeleteDishByID(id)

	if err != nil {
		slog.Error(err.Error())
		if err.Error() == "invalid ID" {
			res.Error = "Invalid ID format"
			w.WriteHeader(http.StatusBadRequest)
		} else if err.Error() == "dish does not exist" {
			res.Error = "Dish not found"
			w.WriteHeader(http.StatusNotFound)
		} else {
			res.Error = "Error while deleting dish from db"
			w.WriteHeader(http.StatusInternalServerError)
		}
		json.NewEncoder(w).Encode(res)
		return
	}
	slog.Info("Dish deleted successfully", slog.Bool("DeletedCount", result))
	res.Data = result
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

func (srv DishService) DeleteAllDishes(w http.ResponseWriter, r *http.Request) {

	res := dto.DishResponse{}

	result, err := srv.DBClient.DeleteAllDishes()

	if err != nil {
		slog.Error(err.Error())
		res.Error = "Error while deleting dishes from db"
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(res)
		return
	}

	slog.Info("All dishes deleted successfully", slog.Int("DeletedCount", result))
	res.Data = result
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

func (srv DishService) GetDishesByDateRange(w http.ResponseWriter, r *http.Request) {

	// res := dto.DishResponse{}

	// result, err := srv.DBClient.DeleteAllDishes()

	// if err != nil {
	// 	slog.Error(err.Error())
	// 	res.Error = "Error while deleting dishes from db"
	// 	w.WriteHeader(http.StatusInternalServerError)
	// 	json.NewEncoder(w).Encode(res)
	// 	return
	// }

	// slog.Info("All dishes deleted successfully", slog.Int("DeletedCount", result))
	// res.Data = result
	// w.WriteHeader(http.StatusOK)
	// json.NewEncoder(w).Encode(res)
}
