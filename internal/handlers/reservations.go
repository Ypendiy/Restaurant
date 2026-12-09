package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/Ypendiy/Restaurant/internal/dto"
)

// GetReservations godoc
// @Summary      Список бронирований
// @Tags         reservations
// @Produce      json
// @Success      200  {array}   dto.ReservationResponse
// @Failure      500  {object}  dto.ErrorResponse
// @Router       /reservations [get]
func (h *Handler) GetReservations(w http.ResponseWriter, r *http.Request) {
	reservations, err := h.Reservations.GetReservations()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, reservations)
}

// CreateReservation godoc
// @Summary      Создать бронирование
// @Description  Столик должен быть свободным, гостей не больше, чем мест. После создания столик получает статус reserved
// @Tags         reservations
// @Accept       json
// @Produce      json
// @Param        input  body      dto.ReservationRequest  true  "Данные бронирования"
// @Success      201    {object}  dto.ReservationResponse
// @Failure      400    {object}  dto.ErrorResponse
// @Failure      404    {object}  dto.ErrorResponse
// @Failure      409    {object}  dto.ErrorResponse
// @Failure      500    {object}  dto.ErrorResponse
// @Router       /reservations [post]
func (h *Handler) CreateReservation(w http.ResponseWriter, r *http.Request) {
	var req dto.ReservationRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}

	res, err := h.Reservations.CreateReservation(req)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

// DeleteReservation godoc
// @Summary      Отменить бронирование
// @Description  Бронь удаляется, столик снова становится свободным
// @Tags         reservations
// @Param        id   path      int  true  "ID бронирования"
// @Success      204
// @Failure      400  {object}  dto.ErrorResponse
// @Failure      404  {object}  dto.ErrorResponse
// @Failure      500  {object}  dto.ErrorResponse
// @Router       /reservations/{id} [delete]
func (h *Handler) DeleteReservation(w http.ResponseWriter, r *http.Request) {
	id, err := getID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id должен быть числом")
		return
	}

	err = h.Reservations.DeleteReservation(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
