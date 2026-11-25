package models

type Table struct {
	ID     int    `json:"id"`
	Number int    `json:"number"`
	Seats  int    `json:"seats"`
	Status string `json:"status"`
}

type Reservation struct {
	ID           int    `json:"id"`
	TableID      int    `json:"table_id"`
	CustomerName string `json:"customer_name"`
	Phone        string `json:"phone"`
	DateTime     string `json:"date_time"`
	Guests       int    `json:"guests"`
}

type Dish struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Category    string  `json:"category"`
}

type OrderItem struct {
	DishID   int `json:"dish_id"`
	Quantity int `json:"quantity"`
}

type Order struct {
	ID      int         `json:"id"`
	TableID int         `json:"table_id"`
	Items   []OrderItem `json:"items"`
	Total   float64     `json:"total"`
	Status  string      `json:"status"`
}

type StatusRequest struct {
	Status string `json:"status"`
}
