package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Ypendiy/Restaurant/internal/models"
	"github.com/Ypendiy/Restaurant/internal/storage"
	"github.com/gorilla/mux"
)

type Handler struct {
	Store *storage.Storage
}

func New(s *storage.Storage) *Handler {
	return &Handler{Store: s}
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func getID(r *http.Request) (int, error) {
	return strconv.Atoi(mux.Vars(r)["id"])
}

func (h *Handler) findTableIndex(id int) int {
	for i, t := range h.Store.Tables {
		if t.ID == id {
			return i
		}
	}
	return -1
}

func (h *Handler) findDish(id int) (models.Dish, bool) {
	for _, d := range h.Store.Dishes {
		if d.ID == id {
			return d, true
		}
	}
	return models.Dish{}, false
}
