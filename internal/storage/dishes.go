package storage

import (
	"github.com/Ypendiy/Restaurant/internal/models"
	"gorm.io/gorm"
)

type DishStorage struct {
	db *gorm.DB
}

func NewDishStorage(db *gorm.DB) *DishStorage {
	return &DishStorage{db: db}
}

// GetDishes возвращает все блюда
func (s *DishStorage) GetDishes() ([]models.Dish, error) {
	dishes := []models.Dish{}
	err := s.db.Order("id").Find(&dishes).Error
	return dishes, err
}

// GetDishByID возвращает блюдо или ErrNotFound
func (s *DishStorage) GetDishByID(id int) (models.Dish, error) {
	var dish models.Dish
	err := s.db.First(&dish, id).Error
	return dish, convertError(err)
}

// CreateDish сохраняет блюдо и возвращает его уже с id
func (s *DishStorage) CreateDish(dish models.Dish) (models.Dish, error) {
	dish.ID = 0
	err := s.db.Create(&dish).Error
	return dish, err
}

// IsDishUsed проверяет, есть ли блюдо в каких-либо заказах
func (s *DishStorage) IsDishUsed(id int) (bool, error) {
	var count int64
	err := s.db.Model(&models.OrderItem{}).Where("dish_id = ?", id).Count(&count).Error
	return count > 0, err
}

// DeleteDish удаляет блюдо
func (s *DishStorage) DeleteDish(id int) error {
	return s.db.Delete(&models.Dish{}, id).Error
}
