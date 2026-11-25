package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/Ypendiy/Restaurant/internal/models"
)

// GET /orders
func (h *Handler) GetOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := h.Orders.GetOrders()
	if err != nil {
		writeServerError(w)
		return
	}
	writeJSON(w, http.StatusOK, orders)
}

// POST /orders
func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var order models.Order
	err := json.NewDecoder(r.Body).Decode(&order)
	if err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}

	_, err = h.Tables.GetTableByID(order.TableID)
	if err != nil {
		writeStorageError(w, err, "столик не найден")
		return
	}
	if len(order.Items) == 0 {
		writeError(w, http.StatusBadRequest, "в заказе нет блюд")
		return
	}

	// Считаем итоговую стоимость по ценам блюд из базы
	total := 0.0
	for _, item := range order.Items {
		dish, err := h.Dishes.GetDishByID(item.DishID)
		if err != nil {
			writeStorageError(w, err, "одно из блюд не найдено")
			return
		}
		if item.Quantity <= 0 {
			writeError(w, http.StatusBadRequest, "количество должно быть больше 0")
			return
		}
		total = total + dish.Price*float64(item.Quantity)
	}

	order.Total = total
	order.Status = "new"

	created, err := h.Orders.CreateOrder(order)
	if err != nil {
		writeServerError(w)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// PATCH /orders/{id}/status
func (h *Handler) UpdateOrderStatus(w http.ResponseWriter, r *http.Request) {
	id, err := getID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id должен быть числом")
		return
	}

	var req models.StatusRequest
	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	if req.Status != "new" && req.Status != "cooking" && req.Status != "ready" &&
		req.Status != "done" && req.Status != "cancelled" {
		writeError(w, http.StatusBadRequest, "допустимые статусы: new, cooking, ready, done, cancelled")
		return
	}

	order, err := h.Orders.UpdateOrderStatus(id, req.Status)
	if err != nil {
		writeStorageError(w, err, "заказ не найден")
		return
	}
	writeJSON(w, http.StatusOK, order)
}

// DELETE /orders/{id}
func (h *Handler) DeleteOrder(w http.ResponseWriter, r *http.Request) {
	id, err := getID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id должен быть числом")
		return
	}

	order, err := h.Orders.GetOrderByID(id)
	if err != nil {
		writeStorageError(w, err, "заказ не найден")
		return
	}
	if order.Status != "new" && order.Status != "cancelled" {
		writeError(w, http.StatusConflict, "удалить можно только заказ со статусом new или cancelled")
		return
	}

	err = h.Orders.DeleteOrder(id)
	if err != nil {
		writeServerError(w)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
