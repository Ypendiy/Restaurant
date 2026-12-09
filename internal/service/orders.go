package service

import (
	"github.com/Ypendiy/Restaurant/internal/dto"
	"github.com/Ypendiy/Restaurant/internal/models"
	"github.com/Ypendiy/Restaurant/internal/storage"
)

type OrderService struct {
	tables *storage.TableStorage
	dishes *storage.DishStorage
	orders *storage.OrderStorage
}

func NewOrderService(
	tables *storage.TableStorage,
	dishes *storage.DishStorage,
	orders *storage.OrderStorage,
) *OrderService {
	return &OrderService{tables: tables, dishes: dishes, orders: orders}
}

// GetOrders возвращает все заказы
func (s *OrderService) GetOrders() ([]dto.OrderResponse, error) {
	orders, err := s.orders.GetOrders()
	if err != nil {
		return nil, err
	}

	result := []dto.OrderResponse{}
	for _, o := range orders {
		result = append(result, toOrderResponse(o))
	}
	return result, nil
}

// CreateOrder проверяет данные, считает сумму и создаёт заказ
func (s *OrderService) CreateOrder(req dto.OrderRequest) (dto.OrderResponse, error) {
	_, err := s.tables.GetTableByID(req.TableID)
	if err != nil {
		return dto.OrderResponse{}, fromStorage(err, "столик не найден")
	}
	if len(req.Items) == 0 {
		return dto.OrderResponse{}, invalid("в заказе нет блюд")
	}

	order := models.Order{
		TableID: req.TableID,
		Status:  "new",
	}

	// Считаем сумму по ценам блюд из базы и собираем позиции заказа
	total := 0.0
	for _, item := range req.Items {
		if item.Quantity <= 0 {
			return dto.OrderResponse{}, invalid("количество должно быть больше 0")
		}
		dish, err := s.dishes.GetDishByID(item.DishID)
		if err != nil {
			return dto.OrderResponse{}, fromStorage(err, "одно из блюд не найдено")
		}
		total = total + dish.Price*float64(item.Quantity)
		order.Items = append(order.Items, models.OrderItem{
			DishID:   item.DishID,
			Quantity: item.Quantity,
		})
	}
	order.Total = total

	created, err := s.orders.CreateOrder(order)
	if err != nil {
		return dto.OrderResponse{}, err
	}
	return toOrderResponse(created), nil
}

// UpdateOrderStatus меняет статус заказа
func (s *OrderService) UpdateOrderStatus(id int, req dto.StatusRequest) (dto.OrderResponse, error) {
	if req.Status != "new" && req.Status != "cooking" && req.Status != "ready" &&
		req.Status != "done" && req.Status != "cancelled" {
		return dto.OrderResponse{}, invalid("допустимые статусы: new, cooking, ready, done, cancelled")
	}

	order, err := s.orders.UpdateOrderStatus(id, req.Status)
	if err != nil {
		return dto.OrderResponse{}, fromStorage(err, "заказ не найден")
	}
	return toOrderResponse(order), nil
}

// DeleteOrder удаляет заказ только в статусах new и cancelled
func (s *OrderService) DeleteOrder(id int) error {
	order, err := s.orders.GetOrderByID(id)
	if err != nil {
		return fromStorage(err, "заказ не найден")
	}
	if order.Status != "new" && order.Status != "cancelled" {
		return conflict("удалить можно только заказ со статусом new или cancelled")
	}

	return s.orders.DeleteOrder(id)
}
