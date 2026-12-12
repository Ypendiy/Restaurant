package storage

import (
	"github.com/Ypendiy/Restaurant/internal/models"
	"gorm.io/gorm"
)

type TableStorage struct {
	db *gorm.DB
}

func NewTableStorage(db *gorm.DB) *TableStorage {
	return &TableStorage{db: db}
}

// GetTables возвращает столики. Если status не пустой, только с этим статусом
func (s *TableStorage) GetTables(status string) ([]models.Table, error) {
	query := s.db.Order("id")
	if status != "" {
		query = query.Where("status = ?", status)
	}

	tables := []models.Table{}
	err := query.Find(&tables).Error
	return tables, err
}

// GetTableByID возвращает столик или ErrNotFound
func (s *TableStorage) GetTableByID(id int) (models.Table, error) {
	var table models.Table
	err := s.db.First(&table, id).Error
	return table, convertError(err)
}

// NumberExists проверяет, есть ли уже столик с таким номером
func (s *TableStorage) NumberExists(number int) (bool, error) {
	var count int64
	err := s.db.Model(&models.Table{}).Where("number = ?", number).Count(&count).Error
	return count > 0, err
}

// CreateTable сохраняет столик и возвращает его уже с id
func (s *TableStorage) CreateTable(table models.Table) (models.Table, error) {
	table.ID = 0
	err := s.db.Create(&table).Error
	return table, err
}

// HasReservations проверяет, есть ли бронирования на этот столик
func (s *TableStorage) HasReservations(id int) (bool, error) {
	var count int64
	err := s.db.Model(&models.Reservation{}).Where("table_id = ?", id).Count(&count).Error
	return count > 0, err
}

// HasOrders проверяет, есть ли заказы на этот столик
func (s *TableStorage) HasOrders(id int) (bool, error) {
	var count int64
	err := s.db.Model(&models.Order{}).Where("table_id = ?", id).Count(&count).Error
	return count > 0, err
}

// DeleteTable удаляет столик
func (s *TableStorage) DeleteTable(id int) error {
	return s.db.Delete(&models.Table{}, id).Error
}

// UpdateTableStatus меняет статус столика
func (s *TableStorage) UpdateTableStatus(id int, status string) (models.Table, error) {
	table, err := s.GetTableByID(id)
	if err != nil {
		return table, err
	}

	err = s.db.Model(&table).Update("status", status).Error
	return table, err
}
