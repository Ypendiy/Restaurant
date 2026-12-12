package main

import (
	"log"
	"net/http"

	_ "github.com/Ypendiy/Restaurant/docs"
	"github.com/Ypendiy/Restaurant/internal/database"
	"github.com/Ypendiy/Restaurant/internal/handlers"
	"github.com/Ypendiy/Restaurant/internal/router"
	"github.com/Ypendiy/Restaurant/internal/service"
	"github.com/Ypendiy/Restaurant/internal/storage"
)

// @title        Restaurant API
// @version      1.0
// @description  API информационной системы ресторана: столики, бронирования, блюда и заказы.
// @host         localhost:8080
// @BasePath     /
func main() {
	db := database.Connect()
	database.Migrate(db)
	database.Seed(db)

	// Слой хранилищ (работа с БД)
	tableStorage := storage.NewTableStorage(db)
	reservationStorage := storage.NewReservationStorage(db)
	dishStorage := storage.NewDishStorage(db)
	orderStorage := storage.NewOrderStorage(db)

	// Слой сервисов (бизнес-логика)
	tableService := service.NewTableService(tableStorage)
	reservationService := service.NewReservationService(tableStorage, reservationStorage)
	dishService := service.NewDishService(dishStorage)
	orderService := service.NewOrderService(tableStorage, dishStorage, orderStorage)

	// Слой обработчиков (HTTP): у каждой сущности свой обработчик
	tableHandler := handlers.NewTableHandler(tableService)
	reservationHandler := handlers.NewReservationHandler(reservationService)
	dishHandler := handlers.NewDishHandler(dishService)
	orderHandler := handlers.NewOrderHandler(orderService)

	r := router.New(tableHandler, reservationHandler, dishHandler, orderHandler)

	log.Println("Сервер запущен на http://localhost:8080")
	log.Println("Swagger: http://localhost:8080/swagger/index.html")
	err := http.ListenAndServe(":8080", r)
	if err != nil {
		log.Fatal(err)
	}
}
