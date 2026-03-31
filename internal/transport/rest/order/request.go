package orderhttp

import (
	domainorder "github.com/JBYERNAR/go-clean-architecture-example/internal/domain/order"
	orderuc "github.com/JBYERNAR/go-clean-architecture-example/internal/usecase/order"
)

type CreateRequest struct {
	ClientName string `json:"client_name"`
	Phone      string `json:"phone"`
	Address    string `json:"address"`
	Price      int64  `json:"price"`
}

func (r CreateRequest) toDTO() orderuc.CreateOrder {
	return orderuc.CreateOrder{
		ClientName: r.ClientName,
		Phone:      r.Phone,
		Address:    r.Address,
		Price:      r.Price,
	}
}

type UpdateStatusRequest struct {
	Status domainorder.Status `json:"status"`
}

func (r UpdateStatusRequest) toDTO(orderID int64) orderuc.UpdateOrderStatus {
	return orderuc.UpdateOrderStatus{
		OrderID: orderID,
		Status:  r.Status,
	}
}
