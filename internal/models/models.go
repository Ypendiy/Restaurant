package models

type Table struct {
	ID     int    `gorm:"primaryKey"`
	Number int    `gorm:"uniqueIndex;not null"`
	Seats  int    `gorm:"not null"`
	Status string `gorm:"not null"`
}

type Reservation struct {
	ID           int `gorm:"primaryKey"`
	TableID      int `gorm:"not null"`
	Table        *Table
	CustomerName string `gorm:"not null"`
	Phone        string `gorm:"not null"`
	DateTime     string `gorm:"not null"`
	Guests       int    `gorm:"not null"`
}

type Dish struct {
	ID          int    `gorm:"primaryKey"`
	Name        string `gorm:"not null"`
	Description string
	Price       float64 `gorm:"type:numeric(10,2);not null"`
	Category    string
}

type Order struct {
	ID      int `gorm:"primaryKey"`
	TableID int `gorm:"not null"`
	Table   *Table
	Items   []OrderItem
	Total   float64 `gorm:"type:numeric(10,2)"`
	Status  string  `gorm:"not null"`
}

type OrderItem struct {
	ID       int `gorm:"primaryKey"`
	OrderID  int `gorm:"not null"`
	DishID   int `gorm:"not null"`
	Dish     *Dish
	Quantity int `gorm:"not null"`
}
