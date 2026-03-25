package customer

type Customer struct {
	ID    string `json:"id" gorm:"column:id;primaryKey"`
	Href  string `json:"href,omitempty" gorm:"column:href"`
	Type  string `json:"@type,omitempty" gorm:"column:at_type"`
	Name  string `json:"name" gorm:"column:name;not null"`
	Email string `json:"email" gorm:"column:email;not null"`
}

func (Customer) TableName() string {
	return "customer"
}
