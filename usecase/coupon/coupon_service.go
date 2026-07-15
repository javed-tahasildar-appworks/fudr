package coupon

import (
	"encoding/json"
	"fudr/dto"
	model "fudr/model/coupon"
	couponInterface "fudr/repository/interfaces"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi"
)

type CouponService struct {
	DBClient couponInterface.CouponInterface
}

func (srv CouponService) CreateCoupon(w http.ResponseWriter, r *http.Request) {

	res := dto.CouponResponse{}

	var couponReq dto.CouponRequest
	err := json.NewDecoder(r.Body).Decode(&couponReq)
	if err != nil {
		slog.Error(err.Error())
		res.Error = "invalid request body"
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(res)
		return
	}

	coupon := model.CouponModel{
		Code:          couponReq.Code,
		DiscountValue: couponReq.DiscountValue,
		DiscountUnit:  couponReq.DiscountUnit,
		ValidFrom:     couponReq.ValidFrom,
		ValidUntil:    couponReq.ValidUntil,
		MaxUsage:      couponReq.MaxUsage,
	}

	result, err := srv.DBClient.CreateCoupon(coupon)
	if err != nil {
		slog.Error(err.Error())
		res.Error = "error while inserting coupon in db"
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(res)
		return
	}

	slog.Info("coupon created successfully", slog.String("_id", result))
	res.Data = result
	json.NewEncoder(w).Encode(res)
}

func (srv CouponService) GetCouponByID(w http.ResponseWriter, r *http.Request) {
	res := dto.CouponResponse{}

	id := chi.URLParam(r, "id")

	if id == "" {
		slog.Error("missing coupon ID")
		res.Error = "missing coupon ID"
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(res)
		return
	}

	coupon, err := srv.DBClient.GetCouponByID(id)
	if err != nil {
		slog.Error(err.Error())
		res.Error = "coupon does not exist"
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(res)
		return
	}

	slog.Info("coupon fetched successfully", slog.String("_id", coupon.ID.Hex()))
	res.Data = coupon
	json.NewEncoder(w).Encode(res)
}

func (srv CouponService) GetAllCoupons(w http.ResponseWriter, r *http.Request) {
	res := dto.CouponResponse{}

	coupons, err := srv.DBClient.GetAllCoupons()
	if err != nil {
		slog.Error(err.Error())
		res.Error = "error while fetching coupons from db"
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(res)
		return
	}

	// Ensure empty slice instead of null
	if coupons == nil {
		coupons = []model.CouponModel{}
	}

	slog.Info("coupons fetched successfully")
	res.Data = coupons
	json.NewEncoder(w).Encode(res)
}

func (srv CouponService) UpdateCouponByID(w http.ResponseWriter, r *http.Request) {
	res := dto.CouponResponse{}

	var couponReq dto.CouponRequest
	err := json.NewDecoder(r.Body).Decode(&couponReq)
	if err != nil {
		slog.Error(err.Error())
		res.Error = "invalid request body"
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(res)
		return
	}

	id := chi.URLParam(r, "id")
	if id == "" {
		slog.Error("missing coupon ID")
		res.Error = "missing coupon ID"
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(res)
		return
	}

	coupon := model.CouponModel{
		Code:          couponReq.Code,
		DiscountValue: couponReq.DiscountValue,
		DiscountUnit:  couponReq.DiscountUnit,
		ValidFrom:     couponReq.ValidFrom,
		ValidUntil:    couponReq.ValidUntil,
		MaxUsage:      couponReq.MaxUsage,
	}

	success, err := srv.DBClient.UpdateCouponByID(id, coupon)
	if err != nil {
		slog.Error(err.Error())
		res.Error = "error while updating coupon in db"
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(res)
		return
	}

	if !success {
		slog.Error("coupon not found for update", slog.String("id", id))
		res.Error = "coupon not found for update"
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(res)
		return
	}

	slog.Info("coupon updated successfully", slog.String("_id", id))
	res.Data = "Coupon updated successfully"
	json.NewEncoder(w).Encode(res)
}

func (srv CouponService) DeleteCouponByID(w http.ResponseWriter, r *http.Request) {
	res := dto.CouponResponse{}

	id := chi.URLParam(r, "id")
	if id == "" {
		slog.Error("missing coupon ID")
		res.Error = "missing coupon ID"
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(res)
		return
	}

	success, err := srv.DBClient.DeleteCouponByID(id)
	if err != nil {
		slog.Error(err.Error())
		res.Error = "error while deleting coupon from db"
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(res)
		return
	}
	if !success {
		slog.Error("coupon not found for deletion", slog.String("id", id))
		res.Error = "coupon not found for deletion"
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(res)
		return
	}
	slog.Info("coupon deleted successfully", slog.String("_id", id))
	res.Data = "Coupon deleted successfully"
	json.NewEncoder(w).Encode(res)
}

func (srv CouponService) DeleteAllCoupons(w http.ResponseWriter, r *http.Request) {

	res := dto.CouponResponse{}

	result, err := srv.DBClient.DeleteAllCoupons()

	if err != nil {
		slog.Error(err.Error())
		res.Error = "error while deleting coupon from db"
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(res)
		return
	}

	slog.Info("All coupons deleted successfully", slog.Int("DeletedCount", result))
	res.Data = result
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

func (srv CouponService) GetCouponsByDateRange(w http.ResponseWriter, r *http.Request) {
	res := dto.CouponResponse{}

	startDate := r.URL.Query().Get("start")
	endDate := r.URL.Query().Get("end")

	if startDate == "" || endDate == "" {
		slog.Error("start and end date are required")
		res.Error = "start and end date are required"
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(res)
		return
	}

	coupons, err := srv.DBClient.GetCouponsByDateRange(startDate, endDate)
	if err != nil {
		slog.Error(err.Error())
		res.Error = "error while fetching coupons from db"
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(res)
		return
	}

	if coupons == nil {
		coupons = []model.CouponModel{}
	}

	slog.Info("coupons fetched successfully by date range")
	res.Data = coupons
	json.NewEncoder(w).Encode(res)
}
