package dto

// ErrorResponse - ответ с ошибкой
type ErrorResponse struct {
	Error string `json:"error" example:"столик не найден"`
}

// ---------- Столики ----------

type TableRequest struct {
	Number int    `json:"number" example:"4"`
	Seats  int    `json:"seats" example:"8"`
	Status string `json:"status" example:"free" enums:"free,reserved,occupied"`
}

type TableResponse struct {
	ID     int    `json:"id" example:"1"`
	Number int    `json:"number" example:"4"`
	Seats  int    `json:"seats" example:"8"`
	Status string `json:"status" example:"free"`
}

// ---------- Бронирования ----------

type ReservationRequest struct {
	TableID      int    `json:"table_id" example:"2"`
	CustomerName string `json:"customer_name" example:"Иван Петров"`
	Phone        string `json:"phone" example:"+79001234567"`
	DateTime     string `json:"date_time" example:"2026-12-20 19:00"`
	Guests       int    `json:"guests" example:"3"`
}

type ReservationResponse struct {
	ID           int            `json:"id" example:"1"`
	TableID      int            `json:"table_id" example:"2"`
	CustomerName string         `json:"customer_name" example:"Иван Петров"`
	Phone        string         `json:"phone" example:"+79001234567"`
	DateTime     string         `json:"date_time" example:"2026-12-20 19:00"`
	Guests       int            `json:"guests" example:"3"`
	Table        *TableResponse `json:"table,omitempty"`
}

// ---------- Блюда ----------

type DishRequest struct {
	Name        string  `json:"name" example:"Тирамису"`
	Description string  `json:"description" example:"Классический итальянский десерт"`
	Price       float64 `json:"price" example:"380"`
	Category    string  `json:"category" example:"Десерты"`
}

type DishResponse struct {
	ID          int     `json:"id" example:"5"`
	Name        string  `json:"name" example:"Тирамису"`
	Description string  `json:"description" example:"Классический итальянский десерт"`
	Price       float64 `json:"price" example:"380"`
	Category    string  `json:"category" example:"Десерты"`
}

// ---------- Заказы ----------

type OrderItemRequest struct {
	DishID   int `json:"dish_id" example:"1"`
	Quantity int `json:"quantity" example:"2"`
}

type OrderRequest struct {
	TableID int                `json:"table_id" example:"2"`
	Items   []OrderItemRequest `json:"items"`
}

type OrderItemResponse struct {
	DishID   int     `json:"dish_id" example:"1"`
	DishName string  `json:"dish_name" example:"Цезарь с курицей"`
	Price    float64 `json:"price" example:"450"`
	Quantity int     `json:"quantity" example:"2"`
}

type OrderResponse struct {
	ID      int                 `json:"id" example:"1"`
	TableID int                 `json:"table_id" example:"2"`
	Items   []OrderItemResponse `json:"items"`
	Total   float64             `json:"total" example:"1050"`
	Status  string              `json:"status" example:"new"`
}

// StatusRequest - запрос на смену статуса заказа
type StatusRequest struct {
	Status string `json:"status" example:"cooking" enums:"new,cooking,ready,done,cancelled"`
}

type TableStatusRequest struct {
	Status string `json:"status" example:"occupied" enums:"free,occupied"`
}
