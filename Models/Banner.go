package Models

type Banner struct {
	Id   uint   `json:"id" gorm:"autoIncrement:false"`
	Name string `json:"name"`
	

	Component *Component `gorm:"foreignKey:Id; references:ID; constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"component,omitempty"`
}

func (b *Banner) TableName() string {
	return "banner"
}
