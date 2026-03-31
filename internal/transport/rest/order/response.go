package orderhttp

import (
	"time"

	domainorder "github.com/JBYERNAR/go-clean-architecture-example/internal/domain/order"
)

type OrderResponse struct {
	ID         int64     `json:"id"`
	ClientName string    `json:"client_name"`
	Phone      string    `json:"phone"`
	Address    string    `json:"address"`
	Status     string    `json:"status"`
	Price      int64     `json:"price"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type ListOrdersResponse struct {
	Items []OrderResponse `json:"items"`
}

func toResponse(order domainorder.Order) OrderResponse {
	return OrderResponse{
		ID:         order.ID,
		ClientName: order.ClientName,
		Phone:      order.Phone,
		Address:    order.Address,
		Status:     string(order.Status),
		Price:      order.Price,
		CreatedAt:  order.CreatedAt,
		UpdatedAt:  order.UpdatedAt,
	}
}
