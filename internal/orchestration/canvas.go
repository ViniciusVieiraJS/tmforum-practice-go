package orchestration

import (
	"fmt"
	"tmforum-go/internal/services/order"
)

type Canvas struct {
	OrderService    order.OrderService
	CustomerGateway CustomerGateway
}

func NewCanvas(o order.OrderService, customerGateway CustomerGateway) *Canvas {
	return &Canvas{
		OrderService:    o,
		CustomerGateway: customerGateway,
	}
}

// Coordena criação de pedido com validação de cliente
func (c *Canvas) HandleNewOrder(o order.Order) error {
	err := c.CustomerGateway.EnsureCustomerExists(o.CustomerID)
	if err != nil {
		return fmt.Errorf("cannot create order: %w", err)
	}

	_, err = c.OrderService.CreateOrder(o)
	if err != nil {
		return fmt.Errorf("order creation failed: %w", err)
	}

	// Aqui poderiam ter outras chamadas: provisionamento, notificações, etc.
	return nil
}
