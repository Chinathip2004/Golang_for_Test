package Models

type Template struct {
	Id              uint   `json:"id"`
	Name            string `json:"name"`
	Description     string `json:"description"`
	CloneTemplateId *uint  `json:"clone_template_id"`

	Checklists *[]Checklist `json:"Checklists" gorm:"foreignKey:TemplateId"`

	DailyCheckManagement *[]DailyCheckManage `json:"dailyCheckManagement" gorm:"foreignKey:TemplateId"`
	//Connect CloneTemplate with FK
	
}

func (b *Template) TableName() string {
	return "template"
}
