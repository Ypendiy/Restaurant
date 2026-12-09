package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/Ypendiy/Restaurant/internal/dto"
)

// GetTables godoc
// @Summary      Список столиков
// @Description  Возвращает все столики. Можно отфильтровать по статусу, например ?status=free
// @Tags         tables
// @Produce      json
// @Param        status  query     string  false  "Статус столика"  Enums(free, reserved, occupied)
// @Success      200     {array}   dto.TableResponse
// @Failure      400     {object}  dto.ErrorResponse
// @Failure      500     {object}  dto.ErrorResponse
// @Router       /tables [get]
func (h *Handler) GetTables(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")

	tables, err := h.Tables.GetTables(status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tables)
}

// CreateTable godoc
// @Summary      Добавить столик
// @Tags         tables
// @Accept       json
// @Produce      json
// @Param        input  body      dto.TableRequest  true  "Данные столика"
// @Success      201    {object}  dto.TableResponse
// @Failure      400    {object}  dto.ErrorResponse
// @Failure      409    {object}  dto.ErrorResponse
// @Failure      500    {object}  dto.ErrorResponse
// @Router       /tables [post]
func (h *Handler) CreateTable(w http.ResponseWriter, r *http.Request) {
	var req dto.TableRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}

	table, err := h.Tables.CreateTable(req)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, table)
}

// DeleteTable godoc
// @Summary      Удалить столик
// @Description  Нельзя удалить столик, на который есть бронирование или заказ
// @Tags         tables
// @Param        id   path      int  true  "ID столика"
// @Success      204
// @Failure      400  {object}  dto.ErrorResponse
// @Failure      404  {object}  dto.ErrorResponse
// @Failure      409  {object}  dto.ErrorResponse
// @Failure      500  {object}  dto.ErrorResponse
// @Router       /tables/{id} [delete]
func (h *Handler) DeleteTable(w http.ResponseWriter, r *http.Request) {
	id, err := getID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id должен быть числом")
		return
	}

	err = h.Tables.DeleteTable(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
