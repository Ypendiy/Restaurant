package models

type Table struct {
	ID     int    `json:"id" gorm:"primaryKey"`
	Number int    `json:"number" gorm:"uniqueIndex;not null"`
	Seats  int    `json:"seats" gorm:"not null"`
	Status string `json:"status" gorm:"not null"`
}

type Reservation struct {
	ID           int    `json:"id" gorm:"primaryKey"`
	TableID      int    `json:"table_id" gorm:"not null"`
	Table        *Table `json:"table,omitempty"`
	CustomerName string `json:"customer_name" gorm:"not null"`
	Phone        string `json:"phone" gorm:"not null"`
	DateTime     string `json:"date_time" gorm:"not null"`
	Guests       int    `json:"guests" gorm:"not null"`
}

type Dish struct {
	ID          int     `json:"id" gorm:"primaryKey"`
	Name        string  `json:"name" gorm:"not null"`
	Description string  `json:"description"`
	Price       float64 `json:"price" gorm:"type:numeric(10,2);not null"`
	Category    string  `json:"category"`
}

type Order struct {
	ID      int         `json:"id" gorm:"primaryKey"`
	TableID int         `json:"table_id" gorm:"not null"`
	Table   *Table      `json:"table,omitempty"`
	Items   []OrderItem `json:"items"`
	Total   float64     `json:"total" gorm:"type:numeric(10,2)"`
	Status  string      `json:"status" gorm:"not null"`
}

type OrderItem struct {
	ID       int   `json:"-" gorm:"primaryKey"`
	OrderID  int   `json:"-" gorm:"not null"`
	DishID   int   `json:"dish_id" gorm:"not null"`
	Dish     *Dish `json:"dish,omitempty"`
	Quantity int   `json:"quantity" gorm:"not null"`
}

type StatusRequest struct {
	Status string `json:"status"`
}
