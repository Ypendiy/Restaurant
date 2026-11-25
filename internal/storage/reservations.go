package storage

import (
	"github.com/Ypendiy/Restaurant/internal/models"
	"gorm.io/gorm"
)

type ReservationStorage struct {
	db *gorm.DB
}

func NewReservationStorage(db *gorm.DB) *ReservationStorage {
	return &ReservationStorage{db: db}
}

// GetReservations возвращает все бронирования вместе со столиками
func (s *ReservationStorage) GetReservations() ([]models.Reservation, error) {
	reservations := []models.Reservation{}
	err := s.db.Preload("Table").Order("id").Find(&reservations).Error
	return reservations, err
}

// GetReservationByID возвращает бронирование со столиком или ErrNotFound
func (s *ReservationStorage) GetReservationByID(id int) (models.Reservation, error) {
	var res models.Reservation
	err := s.db.Preload("Table").First(&res, id).Error
	return res, convertError(err)
}

// CreateReservation сохраняет бронь и ставит столику статус reserved.
// Это делается в транзакции: либо выполнятся обе операции, либо ни одна.
func (s *ReservationStorage) CreateReservation(res models.Reservation) (models.Reservation, error) {
	res.ID = 0
	res.Table = nil

	err := s.db.Transaction(func(tx *gorm.DB) error {
		err := tx.Create(&res).Error
		if err != nil {
			return err
		}
		return tx.Model(&models.Table{}).Where("id = ?", res.TableID).Update("status", "reserved").Error
	})
	if err != nil {
		return res, err
	}

	// Загружаем заново, чтобы в ответе был столик
	return s.GetReservationByID(res.ID)
}

// DeleteReservation удаляет бронь и освобождает столик (тоже в транзакции)
func (s *ReservationStorage) DeleteReservation(id int) error {
	res, err := s.GetReservationByID(id)
	if err != nil {
		return err
	}

	return s.db.Transaction(func(tx *gorm.DB) error {
		err := tx.Model(&models.Table{}).Where("id = ?", res.TableID).Update("status", "free").Error
		if err != nil {
			return err
		}
		return tx.Delete(&models.Reservation{}, id).Error
	})
}
