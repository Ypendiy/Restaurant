package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/Ypendiy/Restaurant/internal/storage"
	"github.com/gorilla/mux"
)

// Handler хранит хранилища, через которые обработчики работают с данными
type Handler struct {
	Tables       *storage.TableStorage
	Reservations *storage.ReservationStorage
	Dishes       *storage.DishStorage
	Orders       *storage.OrderStorage
}

func New(
	tables *storage.TableStorage,
	reservations *storage.ReservationStorage,
	dishes *storage.DishStorage,
	orders *storage.OrderStorage,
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
	writeJSON(w, status, map[string]string{"error": message})
}

// writeServerError отвечает 500, если что-то пошло не так в базе данных
func writeServerError(w http.ResponseWriter) {
	writeError(w, http.StatusInternalServerError, "ошибка базы данных")
}

// writeStorageError: если запись не найдена, отвечает 404, иначе 500
func writeStorageError(w http.ResponseWriter, err error, notFoundMessage string) {
	if errors.Is(err, storage.ErrNotFound) {
		writeError(w, http.StatusNotFound, notFoundMessage)
		return
	}
	writeServerError(w)
}

// getID достаёт число {id} из адреса запроса
func getID(r *http.Request) (int, error) {
	return strconv.Atoi(mux.Vars(r)["id"])
}
