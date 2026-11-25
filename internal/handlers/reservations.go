package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/Ypendiy/Restaurant/internal/models"
)

func (h *Handler) GetReservations(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.Store.Reservations)
}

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

	i := h.findTableIndex(res.TableID)
	if i == -1 {
		writeError(w, http.StatusNotFound, "столик не найден")
		return
	}
	if res.Guests > h.Store.Tables[i].Seats {
		writeError(w, http.StatusBadRequest, "гостей больше, чем мест за столиком")
		return
	}
	if h.Store.Tables[i].Status != "free" {
		writeError(w, http.StatusConflict, "столик сейчас не свободен")
		return
	}

	res.ID = h.Store.NextReservationID
	h.Store.NextReservationID++
	h.Store.Reservations = append(h.Store.Reservations, res)
	h.Store.Tables[i].Status = "reserved"
	writeJSON(w, http.StatusCreated, res)
}

func (h *Handler) DeleteReservation(w http.ResponseWriter, r *http.Request) {
	id, err := getID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id должен быть числом")
		return
	}

	for i, res := range h.Store.Reservations {
		if res.ID == id {
			t := h.findTableIndex(res.TableID)
			if t != -1 {
				h.Store.Tables[t].Status = "free"
			}
			h.Store.Reservations = append(h.Store.Reservations[:i], h.Store.Reservations[i+1:]...)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	writeError(w, http.StatusNotFound, "бронирование не найдено")
}
