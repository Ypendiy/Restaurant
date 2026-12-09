package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Ypendiy/Restaurant/internal/dto"
	"github.com/Ypendiy/Restaurant/internal/service"
	"github.com/gorilla/mux"
)

// Handler хранит сервисы, через которые обработчики выполняют операции
type Handler struct {
	Tables       *service.TableService
	Reservations *service.ReservationService
	Dishes       *service.DishService
	Orders       *service.OrderService
}

func New(
	tables *service.TableService,
	reservations *service.ReservationService,
	dishes *service.DishService,
	orders *service.OrderService,
) *Handler {
	return &Handler{
		Tables:       tables,
		Reservations: reservations,
		Dishes:       dishes,
		Orders:       orders,
	}
}

// writeJSON отправляет ответ в формате JSON с нужным кодом статуса
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// writeError отправляет ошибку в виде {"error": "текст"}
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, dto.ErrorResponse{Error: message})
}

// writeServiceError выбирает HTTP-код по виду ошибки из сервиса
func writeServiceError(w http.ResponseWriter, err error) {
	appErr, ok := err.(*service.AppError)
	if !ok {
		writeError(w, http.StatusInternalServerError, "внутренняя ошибка сервера")
		return
	}

	status := http.StatusInternalServerError
	switch appErr.Kind {
	case service.KindInvalid:
		status = http.StatusBadRequest
	case service.KindNotFound:
		status = http.StatusNotFound
	case service.KindConflict:
		status = http.StatusConflict
	}
	writeError(w, status, appErr.Message)
}

// getID достаёт число {id} из адреса запроса
func getID(r *http.Request) (int, error) {
	return strconv.Atoi(mux.Vars(r)["id"])
}
