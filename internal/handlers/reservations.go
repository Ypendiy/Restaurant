package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/Ypendiy/Restaurant/internal/models"
)

// GET /reservations
func (h *Handler) GetReservations(w http.ResponseWriter, r *http.Request) {
	reservations, err := h.Reservations.GetReservations()
	if err != nil {
		writeServerError(w)
		return
	}
	writeJSON(w, http.StatusOK, reservations)
}

// POST /reservations
func (h *Handler) CreateReservation(w http.ResponseWriter, r *http.Request) {
	var res models.Reservation
	err := json.NewDecoder(r.Body).Decode(&res)
	if err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	if res.CustomerName == "" || res.Phone == "" || res.DateTime == "" || res.Guests <= 0 {
		writeError(w, http.StatusBadRequest, "укажите имя, телефон, дату-время и количество гостей")
		return
	}

	table, err := h.Tables.GetTableByID(res.TableID)
	if err != nil {
		writeStorageError(w, err, "столик не найден")
		return
	}
	if res.Guests > table.Seats {
		writeError(w, http.StatusBadRequest, "гостей больше, чем мест за столиком")
		return
	}
	if table.Status != "free" {
		writeError(w, http.StatusConflict, "столик сейчас не свободен")
		return
	}

	created, err := h.Reservations.CreateReservation(res)
	if err != nil {
		writeServerError(w)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// DELETE /reservations/{id}
func (h *Handler) DeleteReservation(w http.ResponseWriter, r *http.Request) {
	id, err := getID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id должен быть числом")
		return
	}

	err = h.Reservations.DeleteReservation(id)
	if err != nil {
		writeStorageError(w, err, "бронирование не найдено")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
