package Models

type DailyCheckManage struct{
	Id uint `json:"id"`
	RepeatBy string `json:"repeat_by"`
	CreateBy string `json:"create_by"`
	TemplateId uint `json:"template_id"`

	Template *Template `json:"Template" gorm:"foreignKey:TemplateId;references:Id"`
}

