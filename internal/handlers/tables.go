package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/Ypendiy/Restaurant/internal/models"
)

func (h *Handler) GetTables(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	if status == "" {
		writeJSON(w, http.StatusOK, h.Store.Tables)
		return
	}

	result := []models.Table{}
	for _, t := range h.Store.Tables {
		if t.Status == status {
			result = append(result, t)
		}
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) CreateTable(w http.ResponseWriter, r *http.Request) {
	var table models.Table
	err := json.NewDecoder(r.Body).Decode(&table)
	if err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	if table.Number <= 0 || table.Seats <= 0 {
		writeError(w, http.StatusBadRequest, "номер и количество мест должны быть больше 0")
		return
	}
	if table.Status == "" {
		table.Status = "free"
	}
	if table.Status != "free" && table.Status != "reserved" && table.Status != "occupied" {
		writeError(w, http.StatusBadRequest, "статус: free, reserved или occupied")
		return
	}
	for _, t := range h.Store.Tables {
		if t.Number == table.Number {
			writeError(w, http.StatusConflict, "столик с таким номером уже есть")
			return
		}
	}

	table.ID = h.Store.NextTableID
	h.Store.NextTableID++
	h.Store.Tables = append(h.Store.Tables, table)
	writeJSON(w, http.StatusCreated, table)
}

func (h *Handler) DeleteTable(w http.ResponseWriter, r *http.Request) {
	id, err := getID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id должен быть числом")
		return
	}

	i := h.findTableIndex(id)
	if i == -1 {
		writeError(w, http.StatusNotFound, "столик не найден")
		return
	}

	for _, res := range h.Store.Reservations {
		if res.TableID == id {
			writeError(w, http.StatusConflict, "на столик есть бронирование")
			return
		}
	}
	for _, o := range h.Store.Orders {
		if o.TableID == id {
			writeError(w, http.StatusConflict, "на столик есть заказ")
			return
		}
	}

	h.Store.Tables = append(h.Store.Tables[:i], h.Store.Tables[i+1:]...)
	w.WriteHeader(http.StatusNoContent)
}
