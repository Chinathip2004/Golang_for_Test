package Models

type CloneChecklist struct {
	Id uint `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CloneTemplateId  uint   `json:"clonetemplate_id"`

	CloneTemplate *CloneTemplate `json:"CloneTemplate" gorm:"foreignKey:CloneTemplateId;references:Id"`
}