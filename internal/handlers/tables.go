package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/Ypendiy/Restaurant/internal/models"
)

func validTableStatus(s string) bool {
	return s == "free" || s == "reserved" || s == "occupied"
}

// GET /tables и GET /tables?status=free
func (h *Handler) GetTables(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")

	tables, err := h.Tables.GetTables(status)
	if err != nil {
		writeServerError(w)
		return
	}
	writeJSON(w, http.StatusOK, tables)
}

// POST /tables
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
	if !validTableStatus(table.Status) {
		writeError(w, http.StatusBadRequest, "статус: free, reserved или occupied")
		return
	}

	exists, err := h.Tables.NumberExists(table.Number)
	if err != nil {
		writeServerError(w)
		return
	}
	if exists {
		writeError(w, http.StatusConflict, "столик с таким номером уже есть")
		return
	}

	created, err := h.Tables.CreateTable(table)
	if err != nil {
		writeServerError(w)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// DELETE /tables/{id}
func (h *Handler) DeleteTable(w http.ResponseWriter, r *http.Request) {
	id, err := getID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id должен быть числом")
		return
	}

	_, err = h.Tables.GetTableByID(id)
	if err != nil {
		writeStorageError(w, err, "столик не найден")
		return
	}

	// Нельзя удалить столик, на который есть бронь или заказ
	has, err := h.Tables.HasReservations(id)
	if err != nil {
		writeServerError(w)
		return
	}
	if has {
		writeError(w, http.StatusConflict, "на столик есть бронирование")
		return
	}

	has, err = h.Tables.HasOrders(id)
	if err != nil {
		writeServerError(w)
		return
	}
	if has {
		writeError(w, http.StatusConflict, "на столик есть заказ")
		return
	}

	err = h.Tables.DeleteTable(id)
	if err != nil {
		writeServerError(w)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
