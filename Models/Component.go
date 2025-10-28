package Models

type Component struct {
	ID uint `json:"id"`
	Name string `json:"name"`

	Banner *Banner `gorm:"foreignKey:Id;references:ID" json:"banner,omitempty"`
}

func(c *Component)TableName()string{
	return "Component"
}