package service

import (
	"github.com/Ypendiy/Restaurant/internal/dto"
	"github.com/Ypendiy/Restaurant/internal/models"
)

func toTableResponse(t models.Table) dto.TableResponse {
	return dto.TableResponse{
		ID:     t.ID,
		Number: t.Number,
		Seats:  t.Seats,
		Status: t.Status,
	}
}

func toDishResponse(d models.Dish) dto.DishResponse {
	return dto.DishResponse{
		ID:          d.ID,
		Name:        d.Name,
		Description: d.Description,
		Price:       d.Price,
		Category:    d.Category,
	}
}

func toReservationResponse(res models.Reservation) dto.ReservationResponse {
	resp := dto.ReservationResponse{
		ID:           res.ID,
		TableID:      res.TableID,
		CustomerName: res.CustomerName,
		Phone:        res.Phone,
		DateTime:     res.DateTime,
		Guests:       res.Guests,
	}
	if res.Table != nil {
		table := toTableResponse(*res.Table)
		resp.Table = &table
	}
	return resp
}

func toOrderResponse(o models.Order) dto.OrderResponse {
	resp := dto.OrderResponse{
		ID:      o.ID,
		TableID: o.TableID,
		Total:   o.Total,
		Status:  o.Status,
		Items:   []dto.OrderItemResponse{},
	}
	for _, item := range o.Items {
		itemResp := dto.OrderItemResponse{
			DishID:   item.DishID,
			Quantity: item.Quantity,
		}
		if item.Dish != nil {
			itemResp.DishName = item.Dish.Name
			itemResp.Price = item.Dish.Price
		}
		resp.Items = append(resp.Items, itemResp)
	}
	return resp
}
