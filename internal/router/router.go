package router

import (
	"github.com/Ypendiy/Restaurant/internal/handlers"
	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"
)

// New связывает адреса и HTTP-методы с обработчиками
func New(h *handlers.Handler) *mux.Router {
	r := mux.NewRouter()

	// Swagger UI: http://localhost:8080/swagger/index.html
	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	// Столики (фильтр: GET /tables?status=free)
	r.HandleFunc("/tables", h.GetTables).Methods("GET")
	r.HandleFunc("/tables", h.CreateTable).Methods("POST")
	r.HandleFunc("/tables/{id}", h.DeleteTable).Methods("DELETE")

	// Бронирования
	r.HandleFunc("/reservations", h.GetReservations).Methods("GET")
	r.HandleFunc("/reservations", h.CreateReservation).Methods("POST")
	r.HandleFunc("/reservations/{id}", h.DeleteReservation).Methods("DELETE")

	// Блюда
	r.HandleFunc("/dishes", h.GetDishes).Methods("GET")
	r.HandleFunc("/dishes", h.CreateDish).Methods("POST")
	r.HandleFunc("/dishes/{id}", h.DeleteDish).Methods("DELETE")

	// Заказы
	r.HandleFunc("/orders", h.GetOrders).Methods("GET")
	r.HandleFunc("/orders", h.CreateOrder).Methods("POST")
	r.HandleFunc("/orders/{id}/status", h.UpdateOrderStatus).Methods("PATCH")
	r.HandleFunc("/orders/{id}", h.DeleteOrder).Methods("DELETE")

	return r
}
