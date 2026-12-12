package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/Ypendiy/Restaurant/internal/dto"
	"github.com/Ypendiy/Restaurant/internal/service"
)

// DishHandler обрабатывает запросы, связанные с блюдами
type DishHandler struct {
	svc *service.DishService
}

func NewDishHandler(svc *service.DishService) *DishHandler {
	return &DishHandler{svc: svc}
}

// GetDishes godoc
// @Summary      Список блюд
// @Tags         dishes
// @Produce      json
// @Success      200  {array}   dto.DishResponse
// @Failure      500  {object}  dto.ErrorResponse
// @Router       /dishes [get]
func (h *DishHandler) GetDishes(w http.ResponseWriter, r *http.Request) {
	dishes, err := h.svc.GetDishes()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dishes)
}

// CreateDish godoc
// @Summary      Добавить блюдо
// @Tags         dishes
// @Accept       json
// @Produce      json
// @Param        input  body      dto.DishRequest  true  "Данные блюда"
// @Success      201    {object}  dto.DishResponse
// @Failure      400    {object}  dto.ErrorResponse
// @Failure      500    {object}  dto.ErrorResponse
// @Router       /dishes [post]
func (h *DishHandler) CreateDish(w http.ResponseWriter, r *http.Request) {
	var req dto.DishRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}

	dish, err := h.svc.CreateDish(req)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, dish)
}

// DeleteDish godoc
// @Summary      Удалить блюдо
// @Description  Нельзя удалить блюдо, которое есть в заказах
// @Tags         dishes
// @Param        id   path      int  true  "ID блюда"
// @Success      204
// @Failure      400  {object}  dto.ErrorResponse
// @Failure      404  {object}  dto.ErrorResponse
// @Failure      409  {object}  dto.ErrorResponse
// @Failure      500  {object}  dto.ErrorResponse
// @Router       /dishes/{id} [delete]
func (h *DishHandler) DeleteDish(w http.ResponseWriter, r *http.Request) {
	id, err := getID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id должен быть числом")
		return
	}

	err = h.svc.DeleteDish(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
