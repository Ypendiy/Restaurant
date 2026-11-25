package main

import (
	"log"
	"net/http"

	"github.com/Ypendiy/Restaurant/internal/database"
	"github.com/Ypendiy/Restaurant/internal/handlers"
	"github.com/Ypendiy/Restaurant/internal/router"
	"github.com/Ypendiy/Restaurant/internal/storage"
)

func main() {
	db := database.Connect()
	database.Migrate(db)
	database.Seed(db)

	h := handlers.New(
		storage.NewTableStorage(db),
		storage.NewReservationStorage(db),
		storage.NewDishStorage(db),
		storage.NewOrderStorage(db),
	)
	r := router.New(h)

	log.Println("Сервер запущен на http://localhost:8080")
	err := http.ListenAndServe(":8080", r)
	if err != nil {
		log.Fatal(err)
	}
}
