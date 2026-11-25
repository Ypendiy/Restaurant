package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/Ypendiy/Restaurant/internal/models"
)

func (h *Handler) GetDishes(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.Store.Dishes)
}

func (h *Handler) CreateDish(w http.ResponseWriter, r *http.Request) {
	var dish models.Dish
	err := json.NewDecoder(r.Body).Decode(&dish)
	if err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	if dish.Name == "" || dish.Price <= 0 {
		writeError(w, http.StatusBadRequest, "укажите название и цену больше 0")
		return
	}

	dish.ID = h.Store.NextDishID
	h.Store.NextDishID++
	h.Store.Dishes = append(h.Store.Dishes, dish)
	writeJSON(w, http.StatusCreated, dish)
}

func (h *Handler) DeleteDish(w http.ResponseWriter, r *http.Request) {
	id, err := getID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id должен быть числом")
		return
	}

	for i, d := range h.Store.Dishes {
		if d.ID == id {
			h.Store.Dishes = append(h.Store.Dishes[:i], h.Store.Dishes[i+1:]...)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	writeError(w, http.StatusNotFound, "блюдо не найдено")
}
