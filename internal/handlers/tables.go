package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/Ypendiy/Restaurant/internal/dto"
	"github.com/Ypendiy/Restaurant/internal/service"
)

// TableHandler обрабатывает запросы, связанные со столиками
type TableHandler struct {
	svc *service.TableService
}

func NewTableHandler(svc *service.TableService) *TableHandler {
	return &TableHandler{svc: svc}
}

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
func (h *TableHandler) GetTables(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")

	tables, err := h.svc.GetTables(status)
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
func (h *TableHandler) CreateTable(w http.ResponseWriter, r *http.Request) {
	var req dto.TableRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}

	table, err := h.svc.CreateTable(req)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, table)
}

// UpdateTableStatus godoc
// @Summary      Сменить статус столика
// @Description  Вручную можно поставить free (если на столик нет броней) или occupied. Статус reserved ставится автоматически при создании бронирования
// @Tags         tables
// @Accept       json
// @Produce      json
// @Param        id     path      int                     true  "ID столика"
// @Param        input  body      dto.TableStatusRequest  true  "Новый статус"
// @Success      200    {object}  dto.TableResponse
// @Failure      400    {object}  dto.ErrorResponse
// @Failure      404    {object}  dto.ErrorResponse
// @Failure      409    {object}  dto.ErrorResponse
// @Failure      500    {object}  dto.ErrorResponse
// @Router       /tables/{id}/status [patch]
func (h *TableHandler) UpdateTableStatus(w http.ResponseWriter, r *http.Request) {
	id, err := getID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id должен быть числом")
		return
	}

	var req dto.TableStatusRequest
	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}

	table, err := h.svc.UpdateTableStatus(id, req)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, table)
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
func (h *TableHandler) DeleteTable(w http.ResponseWriter, r *http.Request) {
	id, err := getID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id должен быть числом")
		return
	}

	err = h.svc.DeleteTable(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
