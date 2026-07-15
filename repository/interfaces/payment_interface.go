package interfaces

import model "fudr/model/payment"

type PaymentInterface interface {
	CreatePayment(model.PaymentModel) (string, error)           // returns payment ID or error
	GetPaymentByID(string) (model.PaymentModel, error)          // returns payment details or error
	GetAllPayments() ([]model.PaymentModel, error)              // returns all payments or error
	UpdatePaymentByID(string, model.PaymentModel) (bool, error) // returns true if updated successfully, false otherwise
	DeletePaymentByID(string) (bool, error)                     // returns true if deleted successfully, false otherwise
	DeleteAllPayments() (int, error)                            // returns true if all payments deleted successfully, false otherwise

	//	Get Payments based on the date range
	GetPaymentsByDateRange(startDate string, endDate string) ([]model.PaymentModel, error) // returns payments within the specified date range or error
}
