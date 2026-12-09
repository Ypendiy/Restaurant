package service

import (
	"github.com/Ypendiy/Restaurant/internal/dto"
	"github.com/Ypendiy/Restaurant/internal/models"
	"github.com/Ypendiy/Restaurant/internal/storage"
)

type DishService struct {
	dishes *storage.DishStorage
}

func NewDishService(dishes *storage.DishStorage) *DishService {
	return &DishService{dishes: dishes}
}

// GetDishes возвращает все блюда
func (s *DishService) GetDishes() ([]dto.DishResponse, error) {
	dishes, err := s.dishes.GetDishes()
	if err != nil {
		return nil, err
	}

	result := []dto.DishResponse{}
	for _, d := range dishes {
		result = append(result, toDishResponse(d))
	}
	return result, nil
}

// CreateDish проверяет данные и создаёт блюдо
func (s *DishService) CreateDish(req dto.DishRequest) (dto.DishResponse, error) {
	if req.Name == "" || req.Price <= 0 {
		return dto.DishResponse{}, invalid("укажите название и цену больше 0")
	}

	// DTO запроса превращаем в модель
	dish := models.Dish{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Category:    req.Category,
	}
	created, err := s.dishes.CreateDish(dish)
	if err != nil {
		return dto.DishResponse{}, err
	}
	return toDishResponse(created), nil
}

// DeleteDish удаляет блюдо, если его нет в заказах
func (s *DishService) DeleteDish(id int) error {
	_, err := s.dishes.GetDishByID(id)
	if err != nil {
		return fromStorage(err, "блюдо не найдено")
	}

	used, err := s.dishes.IsDishUsed(id)
	if err != nil {
		return err
	}
	if used {
		return conflict("блюдо есть в заказах, удалить нельзя")
	}

	return s.dishes.DeleteDish(id)
}
