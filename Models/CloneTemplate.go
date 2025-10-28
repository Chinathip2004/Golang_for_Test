package Models

type CloneTemplate struct {
	Id   uint   `json:"id"`
	Name string `json:"name"`
	Description string `json:description`
	TemplateId uint `json:template_id`
	Template *Template `json:"Template" gorm:"foreignKey:TemplateId;references:Id"`

	CloneChecklists *[]CloneChecklist `json:"CloneChecklists" gorm:"foreignKey:CloneTemplateId"`
	CloneDM *[]CloneDM `json:"CloneDM" gorm:"foreignKey:CloneTemplateId"`

}

func (b *CloneTemplate) TableName() string {
	return "cloneTemplate"
}
