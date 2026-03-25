package order

type Order struct {
	ID         string `json:"id" gorm:"column:id;primaryKey"`
	Href       string `json:"href,omitempty" gorm:"column:href"`
	Type       string `json:"@type,omitempty" gorm:"column:at_type"`
	CustomerID string `json:"customer_id" gorm:"column:customer_id;not null"`
	Product    string `json:"product" gorm:"column:product;not null"`
}

func (Order) TableName() string {
	return "product_order"
}
