package storage

import (
	"github.com/Ypendiy/Restaurant/internal/models"
	"gorm.io/gorm"
)

type OrderStorage struct {
	db *gorm.DB
}

func NewOrderStorage(db *gorm.DB) *OrderStorage {
	return &OrderStorage{db: db}
}

// GetOrders возвращает все заказы со столиками и блюдами
func (s *OrderStorage) GetOrders() ([]models.Order, error) {
	orders := []models.Order{}
	err := s.db.Preload("Table").Preload("Items.Dish").Order("id").Find(&orders).Error
	return orders, err
}

// GetOrderByID возвращает заказ со столиком и блюдами или ErrNotFound
func (s *OrderStorage) GetOrderByID(id int) (models.Order, error) {
	var order models.Order
	err := s.db.Preload("Table").Preload("Items.Dish").First(&order, id).Error
	return order, convertError(err)
}

// CreateOrder сохраняет заказ вместе с его позициями
func (s *OrderStorage) CreateOrder(order models.Order) (models.Order, error) {
	order.ID = 0
	order.Table = nil
	for i := range order.Items {
		order.Items[i].Dish = nil
	}

	err := s.db.Create(&order).Error
	if err != nil {
		return order, err
	}

	// Загружаем заново, чтобы в ответе были столик и названия блюд
	return s.GetOrderByID(order.ID)
}

// UpdateOrderStatus меняет статус заказа
func (s *OrderStorage) UpdateOrderStatus(id int, status string) (models.Order, error) {
	order, err := s.GetOrderByID(id)
	if err != nil {
		return order, err
	}

	err = s.db.Model(&order).Update("status", status).Error
	return order, err
}

// DeleteOrder удаляет сначала позиции заказа, затем сам заказ
func (s *OrderStorage) DeleteOrder(id int) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		err := tx.Where("order_id = ?", id).Delete(&models.OrderItem{}).Error
		if err != nil {
			return err
		}
		return tx.Delete(&models.Order{}, id).Error
	})
}
