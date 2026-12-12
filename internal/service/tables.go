package service

import (
	"github.com/Ypendiy/Restaurant/internal/dto"
	"github.com/Ypendiy/Restaurant/internal/models"
	"github.com/Ypendiy/Restaurant/internal/storage"
)

type TableService struct {
	tables *storage.TableStorage
}

func NewTableService(tables *storage.TableStorage) *TableService {
	return &TableService{tables: tables}
}

func validTableStatus(s string) bool {
	return s == "free" || s == "reserved" || s == "occupied"
}

// GetTables возвращает столики, при необходимости фильтруя по статусу
func (s *TableService) GetTables(status string) ([]dto.TableResponse, error) {
	if status != "" && !validTableStatus(status) {
		return nil, invalid("статус: free, reserved или occupied")
	}

	tables, err := s.tables.GetTables(status)
	if err != nil {
		return nil, err
	}

	result := []dto.TableResponse{}
	for _, t := range tables {
		result = append(result, toTableResponse(t))
	}
	return result, nil
}

// CreateTable проверяет данные и создаёт столик
func (s *TableService) CreateTable(req dto.TableRequest) (dto.TableResponse, error) {
	if req.Number <= 0 || req.Seats <= 0 {
		return dto.TableResponse{}, invalid("номер и количество мест должны быть больше 0")
	}
	if req.Status == "" {
		req.Status = "free"
	}
	if !validTableStatus(req.Status) {
		return dto.TableResponse{}, invalid("статус: free, reserved или occupied")
	}

	exists, err := s.tables.NumberExists(req.Number)
	if err != nil {
		return dto.TableResponse{}, err
	}
	if exists {
		return dto.TableResponse{}, conflict("столик с таким номером уже есть")
	}

	// DTO запроса превращаем в модель
	table := models.Table{
		Number: req.Number,
		Seats:  req.Seats,
		Status: req.Status,
	}
	created, err := s.tables.CreateTable(table)
	if err != nil {
		return dto.TableResponse{}, err
	}
	return toTableResponse(created), nil
}

// DeleteTable удаляет столик, если на него нет броней и заказов
func (s *TableService) DeleteTable(id int) error {
	_, err := s.tables.GetTableByID(id)
	if err != nil {
		return fromStorage(err, "столик не найден")
	}

	has, err := s.tables.HasReservations(id)
	if err != nil {
		return err
	}
	if has {
		return conflict("на столик есть бронирование")
	}

	has, err = s.tables.HasOrders(id)
	if err != nil {
		return err
	}
	if has {
		return conflict("на столик есть заказ")
	}

	return s.tables.DeleteTable(id)
}

func (s *TableService) UpdateTableStatus(id int, req dto.TableStatusRequest) (dto.TableResponse, error) {
	if !validTableStatus(req.Status) {
		return dto.TableResponse{}, invalid("статус: free или occupied")
	}
	if req.Status == "reserved" {
		return dto.TableResponse{}, invalid("статус reserved ставится автоматически при создании бронирования")
	}

	_, err := s.tables.GetTableByID(id)
	if err != nil {
		return dto.TableResponse{}, fromStorage(err, "столик не найден")
	}

	if req.Status == "free" {
		has, err := s.tables.HasReservations(id)
		if err != nil {
			return dto.TableResponse{}, err
		}
		if has {
			return dto.TableResponse{}, conflict("на столик есть бронирование, сначала отмените его")
		}
	}

	table, err := s.tables.UpdateTableStatus(id, req.Status)
	if err != nil {
		return dto.TableResponse{}, err
	}
	return toTableResponse(table), nil
}
