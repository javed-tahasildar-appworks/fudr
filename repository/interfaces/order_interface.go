package interfaces

import model "fudr/model/order"

type OrderInterface interface {
	CreateOrder(model.OrderModel) (string, error)           // returns order ID or error
	GetOrdersByID(string) (model.OrderModel, error)         // returns order details or error
	GetAllOrders() ([]model.OrderModel, error)              // returns all orders or error
	UpdateOrderByID(string, model.OrderModel) (bool, error) // returns true if updated successfully, false otherwise
	DeleteOrderByID(string) (bool, error)                   // returns true if deleted successfully, false otherwise
	DeleteAllOrders() (int, error)                          // returns true if all orders deleted successfully, false otherwise

	// Get Orders based on the date range
	GetOrdersByDateRange(startDate string, endDate string) ([]model.OrderModel, error) // returns orders within the specified date range or error
}
