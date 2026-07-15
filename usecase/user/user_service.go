package user

import (
	"encoding/json"
	"fudr/dto"
	model "fudr/model/user"
	userInterface "fudr/repository/interfaces"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	DBClient userInterface.UserInterface
}

func (srv UserService) CreateUser(w http.ResponseWriter, r *http.Request) {

	res := dto.UserResponse{}

	var userReq dto.UserRequest
	err := json.NewDecoder(r.Body).Decode(&userReq)
	if err != nil {
		slog.Error(err.Error())
		res.Error = "Invalid request body"
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(res)
		return
	}

	hashedPassword, err := hashPassword(userReq.PasswordHash)
	if err != nil {
		slog.Error(err.Error())
		res.Error = "Failed to hash password"
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(res)
		return
	}

	user := model.UserModel{
		FirstName:     userReq.FirstName,
		LastName:      userReq.LastName,
		Email:         userReq.Email,
		PasswordHash:  hashedPassword,
		Role:          userReq.Role,
		EmailVerified: userReq.EmailVerified,
		Phone:         userReq.Phone,
		LoyaltyPoints: userReq.LoyaltyPoints,
		Addresses:     convertToModelAddresses(userReq.Addresses),
	}

	result, err := srv.DBClient.CreateUser(user)
	if err != nil {
		slog.Error(err.Error())
		res.Error = "Error while inserting user in db"
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(res)
		return
	}

	slog.Info("User created successfully", slog.String("_id", result))
	res.Data = result
	json.NewEncoder(w).Encode(res)
}

func convertToModelAddresses(dtoAddresses []dto.AddressDTO) []model.Address {
	addresses := make([]model.Address, len(dtoAddresses))
	for i, a := range dtoAddresses {
		addresses[i] = model.Address{
			Country: a.Country,
			Street1: a.Street1,
			Street2: a.Street2,
			City:    a.City,
			State:   a.State,
			Zip:     a.Zip,
		}
	}
	return addresses
}

func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func (srv UserService) GetUserByID(w http.ResponseWriter, r *http.Request) {

	res := dto.UserResponse{}

	id := chi.URLParam(r, "id")

	if id == "" {
		slog.Error("ID is required")
		res.Error = "ID is required"
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(res)
		return
	}

	user, err := srv.DBClient.GetUserByID(id)

	if err != nil {
		slog.Error(err.Error())
		if err.Error() == "invalid ID" {
			res.Error = "Invalid ID Format"
			w.WriteHeader(http.StatusBadRequest)
		} else if err.Error() == "user does not exist" {
			res.Error = "User does not exist"
			w.WriteHeader(http.StatusNotFound)
		} else {
			res.Error = "Error while fetching user from db"
			w.WriteHeader(http.StatusInternalServerError)
		}
		json.NewEncoder(w).Encode(res)
		return
	}
	slog.Info("User fetched successfully")
	res.Data = user
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

func (srv UserService) GetAllUsers(w http.ResponseWriter, r *http.Request) {

	res := dto.UserResponse{}

	users, err := srv.DBClient.GetAllUsers()

	if err != nil {
		slog.Error(err.Error())
		res.Error = "Error while fetching users from db"
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(res)
		return
	}

	// Ensure empty slice instead of null
	if users == nil {
		users = []model.UserModel{}
	}

	slog.Info("Users fetched successfully")
	res.Data = users
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)

}

func (srv UserService) UpdateUserByID(w http.ResponseWriter, r *http.Request) {

	res := dto.UserResponse{}

	id := chi.URLParam(r, "id")
	if id == "" {
		slog.Error("id is required")
		res.Error = "id is required"
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(res)
		return
	}

	var userReq dto.UserRequest
	err := json.NewDecoder(r.Body).Decode(&userReq)
	if err != nil {
		slog.Error(err.Error())
		res.Error = "invalid request body"
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(res)
		return
	}

	hashedPassword, err := hashPassword(userReq.PasswordHash)
	if err != nil {
		slog.Error(err.Error())
		res.Error = "error while hashing password"
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(res)
		return
	}

	user := model.UserModel{
		FirstName:     userReq.FirstName,
		LastName:      userReq.LastName,
		Email:         userReq.Email,
		PasswordHash:  hashedPassword,
		Role:          userReq.Role,
		EmailVerified: userReq.EmailVerified,
		Phone:         userReq.Phone,
		LoyaltyPoints: userReq.LoyaltyPoints,
		Addresses:     convertToModelAddresses(userReq.Addresses),
	}

	result, err := srv.DBClient.UpdateUserByID(id, user)

	if err != nil {
		slog.Error(err.Error())
		if err.Error() == "invalid ID" {
			res.Error = "Invalid ID format"
			w.WriteHeader(http.StatusBadRequest)
		} else if err.Error() == "Record does not exist" {
			res.Error = "User not found"
			w.WriteHeader(http.StatusNotFound)
		} else {
			res.Error = "Error while updating user in db"
			w.WriteHeader(http.StatusInternalServerError)
		}
		json.NewEncoder(w).Encode(res)
		return
	}
	slog.Info("User updated successfully", slog.Bool("ModifiedCount", result))
	res.Data = result
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

func (srv UserService) DeleteUserByID(w http.ResponseWriter, r *http.Request) {

	res := dto.UserResponse{}

	id := chi.URLParam(r, "id")
	if id == "" {
		slog.Error("ID is required")
		res.Error = "ID is required"
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(res)
		return
	}

	result, err := srv.DBClient.DeleteUserByID(id)

	if err != nil {
		slog.Error(err.Error())
		if err.Error() == "invalid ID" {
			res.Error = "Invalid ID format"
			w.WriteHeader(http.StatusBadRequest)
		} else if err.Error() == "Record does not exist" {
			res.Error = "User not found"
			w.WriteHeader(http.StatusNotFound)
		} else {
			res.Error = "Error while deleting user from db"
			w.WriteHeader(http.StatusInternalServerError)
		}
		json.NewEncoder(w).Encode(res)
		return
	}
	slog.Info("User deleted successfully", slog.Bool("DeletedCount", result))
	res.Data = result
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

func (srv UserService) DeleteAllUsers(w http.ResponseWriter, r *http.Request) {

	res := dto.UserResponse{}

	result, err := srv.DBClient.DeleteAllUsers()

	if err != nil {
		slog.Error(err.Error())
		res.Error = "Error while deleting users from db"
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(res)
		return
	}

	slog.Info("All users deleted successfully", slog.Int("DeletedCount", result))
	res.Data = result
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}
