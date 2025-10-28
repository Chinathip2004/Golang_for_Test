package Models

type Checklist struct {
	Id          uint   `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	TemplateId  uint   `json:"template_id"`

	Template *Template `json:"Template" gorm:"foreignKey:TemplateId;references:Id"`
}



func (b *Checklist) TableName() string {
	return "checklists"
}
