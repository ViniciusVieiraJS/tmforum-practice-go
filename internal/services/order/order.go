package order

import (
	"errors"

	"gorm.io/gorm"
)

type OrderService interface {
	CreateOrder(o Order) (Order, error)
	GetOrder(id string) (Order, error)
}

type OrderServiceImpl struct {
	db *gorm.DB
}

func NewOrderService(db *gorm.DB) OrderService {
	return &OrderServiceImpl{db: db}
}

func (s *OrderServiceImpl) CreateOrder(o Order) (Order, error) {
	if o.Href == "" {
		o.Href = "/tmf-api/productOrdering/v4/productOrder/" + o.ID
	}
	if o.Type == "" {
		o.Type = "ProductOrder"
	}

	err := s.db.Create(&o).Error
	if err != nil {
		return Order{}, err
	}

	return o, nil
}

func (s *OrderServiceImpl) GetOrder(id string) (Order, error) {
	var o Order
	err := s.db.Where("id = ?", id).First(&o).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Order{}, errors.New("order not found")
		}
		return Order{}, err
	}

	return o, nil
}
