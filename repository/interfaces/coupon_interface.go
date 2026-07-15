package interfaces

import model "fudr/model/coupon"

type CouponInterface interface {
	CreateCoupon(model.CouponModel) (string, error)           // returns coupon ID or error
	GetCouponByID(string) (model.CouponModel, error)          // returns coupon details or error
	GetAllCoupons() ([]model.CouponModel, error)              // returns all coupons or error
	UpdateCouponByID(string, model.CouponModel) (bool, error) // returns true if updated successfully, false otherwise
	DeleteCouponByID(string) (bool, error)                    // returns true if deleted successfully, false otherwise
	DeleteAllCoupons() (int, error)                           // returns true if all coupons deleted successfully, false otherwise
	// Get Coupons based on the date range
	GetCouponsByDateRange(startDate string, endDate string) ([]model.CouponModel, error) // returns coupons within the specified date range or error
}
