package service

import (
	"github.com/Ypendiy/Restaurant/internal/dto"
	"github.com/Ypendiy/Restaurant/internal/models"
	"github.com/Ypendiy/Restaurant/internal/storage"
)

type ReservationService struct {
	tables       *storage.TableStorage
	reservations *storage.ReservationStorage
}

func NewReservationService(
	tables *storage.TableStorage,
	reservations *storage.ReservationStorage,
) *ReservationService {
	return &ReservationService{tables: tables, reservations: reservations}
}

// GetReservations возвращает все бронирования
func (s *ReservationService) GetReservations() ([]dto.ReservationResponse, error) {
	reservations, err := s.reservations.GetReservations()
	if err != nil {
		return nil, err
	}

	result := []dto.ReservationResponse{}
	for _, res := range reservations {
		result = append(result, toReservationResponse(res))
	}
	return result, nil
}

// CreateReservation проверяет данные и правила, затем создаёт бронь
func (s *ReservationService) CreateReservation(req dto.ReservationRequest) (dto.ReservationResponse, error) {
	if req.CustomerName == "" || req.Phone == "" || req.DateTime == "" || req.Guests <= 0 {
		return dto.ReservationResponse{}, invalid("укажите имя, телефон, дату-время и количество гостей")
	}

	table, err := s.tables.GetTableByID(req.TableID)
	if err != nil {
		return dto.ReservationResponse{}, fromStorage(err, "столик не найден")
	}
	if req.Guests > table.Seats {
		return dto.ReservationResponse{}, invalid("гостей больше, чем мест за столиком")
	}
	if table.Status != "free" {
		return dto.ReservationResponse{}, conflict("столик сейчас не свободен")
	}

	// DTO запроса превращаем в модель
	res := models.Reservation{
		TableID:      req.TableID,
		CustomerName: req.CustomerName,
		Phone:        req.Phone,
		DateTime:     req.DateTime,
		Guests:       req.Guests,
	}
	created, err := s.reservations.CreateReservation(res)
	if err != nil {
		return dto.ReservationResponse{}, err
	}
	return toReservationResponse(created), nil
}

// DeleteReservation отменяет бронь
func (s *ReservationService) DeleteReservation(id int) error {
	err := s.reservations.DeleteReservation(id)
	return fromStorage(err, "бронирование не найдено")
}
