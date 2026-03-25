package customer

import (
	"errors"

	"gorm.io/gorm"
)

type CustomerService interface {
	GetCustomer(id string) (Customer, error)
	CreateCustomer(c Customer) (Customer, error)
}

type CustomerServiceImpl struct {
	db *gorm.DB
}

func NewCustomerService(db *gorm.DB) CustomerService {
	return &CustomerServiceImpl{db: db}
}

func (s *CustomerServiceImpl) GetCustomer(id string) (Customer, error) {
	var c Customer
	err := s.db.Where("id = ?", id).First(&c).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Customer{}, errors.New("customer not found")
		}
		return Customer{}, err
	}
	return c, nil
}

func (s *CustomerServiceImpl) CreateCustomer(c Customer) (Customer, error) {
	if c.Href == "" {
		c.Href = "/tmf-api/customerManagement/v4/customer/" + c.ID
	}
	if c.Type == "" {
		c.Type = "Customer"
	}

	err := s.db.Create(&c).Error
	if err != nil {
		return Customer{}, err
	}

	return c, nil
}
