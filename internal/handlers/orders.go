package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/Ypendiy/Restaurant/internal/dto"
)

// GetOrders godoc
// @Summary      Список заказов
// @Tags         orders
// @Produce      json
// @Success      200  {array}   dto.OrderResponse
// @Failure      500  {object}  dto.ErrorResponse
// @Router       /orders [get]
func (h *Handler) GetOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := h.Orders.GetOrders()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, orders)
}

// CreateOrder godoc
// @Summary      Создать заказ
// @Description  Сумма заказа рассчитывается автоматически по ценам блюд, статус при создании new
// @Tags         orders
// @Accept       json
// @Produce      json
// @Param        input  body      dto.OrderRequest  true  "Данные заказа"
// @Success      201    {object}  dto.OrderResponse
// @Failure      400    {object}  dto.ErrorResponse
// @Failure      404    {object}  dto.ErrorResponse
// @Failure      500    {object}  dto.ErrorResponse
// @Router       /orders [post]
func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var req dto.OrderRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}

	order, err := h.Orders.CreateOrder(req)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, order)
}

// UpdateOrderStatus godoc
// @Summary      Сменить статус заказа
// @Tags         orders
// @Accept       json
// @Produce      json
// @Param        id     path      int                true  "ID заказа"
// @Param        input  body      dto.StatusRequest  true  "Новый статус"
// @Success      200    {object}  dto.OrderResponse
// @Failure      400    {object}  dto.ErrorResponse
// @Failure      404    {object}  dto.ErrorResponse
// @Failure      500    {object}  dto.ErrorResponse
// @Router       /orders/{id}/status [patch]
func (h *Handler) UpdateOrderStatus(w http.ResponseWriter, r *http.Request) {
	id, err := getID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id должен быть числом")
		return
	}

	var req dto.StatusRequest
	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}

	order, err := h.Orders.UpdateOrderStatus(id, req)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, order)
}

// DeleteOrder godoc
// @Summary      Удалить заказ
// @Description  Удалить можно только заказ со статусом new или cancelled
// @Tags         orders
// @Param        id   path      int  true  "ID заказа"
// @Success      204
// @Failure      400  {object}  dto.ErrorResponse
// @Failure      404  {object}  dto.ErrorResponse
// @Failure      409  {object}  dto.ErrorResponse
// @Failure      500  {object}  dto.ErrorResponse
// @Router       /orders/{id} [delete]
func (h *Handler) DeleteOrder(w http.ResponseWriter, r *http.Request) {
	id, err := getID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id должен быть числом")
		return
	}

	err = h.Orders.DeleteOrder(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
