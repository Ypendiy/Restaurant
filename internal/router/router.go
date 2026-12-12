package router

import (
	"github.com/Ypendiy/Restaurant/internal/handlers"
	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"
)

func New(
	tables *handlers.TableHandler,
	reservations *handlers.ReservationHandler,
	dishes *handlers.DishHandler,
	orders *handlers.OrderHandler,
) *mux.Router {
	r := mux.NewRouter()

	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	// Столики
	r.HandleFunc("/tables", tables.GetTables).Methods("GET")
	r.HandleFunc("/tables", tables.CreateTable).Methods("POST")
	r.HandleFunc("/tables/{id}/status", tables.UpdateTableStatus).Methods("PATCH")
	r.HandleFunc("/tables/{id}", tables.DeleteTable).Methods("DELETE")

	// Бронирования
	r.HandleFunc("/reservations", reservations.GetReservations).Methods("GET")
	r.HandleFunc("/reservations", reservations.CreateReservation).Methods("POST")
	r.HandleFunc("/reservations/{id}", reservations.DeleteReservation).Methods("DELETE")

	// Блюда
	r.HandleFunc("/dishes", dishes.GetDishes).Methods("GET")
	r.HandleFunc("/dishes", dishes.CreateDish).Methods("POST")
	r.HandleFunc("/dishes/{id}", dishes.DeleteDish).Methods("DELETE")

	// Заказы
	r.HandleFunc("/orders", orders.GetOrders).Methods("GET")
	r.HandleFunc("/orders", orders.CreateOrder).Methods("POST")
	r.HandleFunc("/orders/{id}/status", orders.UpdateOrderStatus).Methods("PATCH")
	r.HandleFunc("/orders/{id}", orders.DeleteOrder).Methods("DELETE")

	return r
}
