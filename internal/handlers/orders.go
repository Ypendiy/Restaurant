package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/Ypendiy/Restaurant/internal/models"
)

func (h *Handler) GetOrders(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.Store.Orders)
}

func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var order models.Order
	err := json.NewDecoder(r.Body).Decode(&order)
	if err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	if h.findTableIndex(order.TableID) == -1 {
		writeError(w, http.StatusNotFound, "столик не найден")
		return
	}
	if len(order.Items) == 0 {
		writeError(w, http.StatusBadRequest, "в заказе нет блюд")
		return
	}

	// Считаем итоговую стоимость по ценам из меню
	total := 0.0
	for _, item := range order.Items {
		dish, found := h.findDish(item.DishID)
		if !found {
			writeError(w, http.StatusNotFound, "одно из блюд не найдено")
			return
		}
		if item.Quantity <= 0 {
			writeError(w, http.StatusBadRequest, "количество должно быть больше 0")
			return
		}
		total = total + dish.Price*float64(item.Quantity)
	}

	order.ID = h.Store.NextOrderID
	h.Store.NextOrderID++
	order.Total = total
	order.Status = "new"
	h.Store.Orders = append(h.Store.Orders, order)
	writeJSON(w, http.StatusCreated, order)
}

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

	for i := range h.Store.Orders {
		if h.Store.Orders[i].ID == id {
			h.Store.Orders[i].Status = req.Status
			writeJSON(w, http.StatusOK, h.Store.Orders[i])
			return
		}
	}
	writeError(w, http.StatusNotFound, "заказ не найден")
}

func (h *Handler) DeleteOrder(w http.ResponseWriter, r *http.Request) {
	id, err := getID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id должен быть числом")
		return
	}

	for i, o := range h.Store.Orders {
		if o.ID == id {
			if o.Status != "new" && o.Status != "cancelled" {
				writeError(w, http.StatusConflict, "удалить можно только заказ со статусом new или cancelled")
				return
			}
			h.Store.Orders = append(h.Store.Orders[:i], h.Store.Orders[i+1:]...)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	writeError(w, http.StatusNotFound, "заказ не найден")
}
