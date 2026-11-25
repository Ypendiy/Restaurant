package storage

import "github.com/Ypendiy/Restaurant/internal/models"

type Storage struct {
	Tables       []models.Table
	Reservations []models.Reservation
	Dishes       []models.Dish
	Orders       []models.Order

	NextTableID       int
	NextReservationID int
	NextDishID        int
	NextOrderID       int
}

func New() *Storage {
	return &Storage{
		Tables: []models.Table{
			{ID: 1, Number: 1, Seats: 2, Status: "free"},
			{ID: 2, Number: 2, Seats: 4, Status: "free"},
			{ID: 3, Number: 3, Seats: 6, Status: "free"},
		},
		Reservations: []models.Reservation{},
		Dishes: []models.Dish{
			{ID: 1, Name: "Цезарь с курицей", Description: "Салат с курицей и сухариками", Price: 450, Category: "Салаты"},
			{ID: 2, Name: "Борщ", Description: "Борщ со сметаной", Price: 320, Category: "Супы"},
			{ID: 3, Name: "Стейк рибай", Description: "Говяжий стейк на гриле", Price: 1800, Category: "Горячее"},
			{ID: 4, Name: "Морс клюквенный", Description: "Домашний морс", Price: 150, Category: "Напитки"},
		},
		Orders: []models.Order{},

		NextTableID:       4,
		NextReservationID: 1,
		NextDishID:        5,
		NextOrderID:       1,
	}
}
