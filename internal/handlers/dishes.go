package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/Ypendiy/Restaurant/internal/models"
)

// GET /dishes
func (h *Handler) GetDishes(w http.ResponseWriter, r *http.Request) {
	dishes, err := h.Dishes.GetDishes()
	if err != nil {
		writeServerError(w)
		return
	}
	writeJSON(w, http.StatusOK, dishes)
}

// POST /dishes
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

	created, err := h.Dishes.CreateDish(dish)
	if err != nil {
		writeServerError(w)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// DELETE /dishes/{id}
func (h *Handler) DeleteDish(w http.ResponseWriter, r *http.Request) {
	id, err := getID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id должен быть числом")
		return
	}

	_, err = h.Dishes.GetDishByID(id)
	if err != nil {
		writeStorageError(w, err, "блюдо не найдено")
		return
	}

	// Нельзя удалить блюдо, которое есть в заказах
	used, err := h.Dishes.IsDishUsed(id)
	if err != nil {
		writeServerError(w)
		return
	}
	if used {
		writeError(w, http.StatusConflict, "блюдо есть в заказах, удалить нельзя")
		return
	}

	err = h.Dishes.DeleteDish(id)
	if err != nil {
		writeServerError(w)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
