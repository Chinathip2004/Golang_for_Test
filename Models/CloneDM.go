package Models


type CloneDM struct{
	Id	 uint `json:"id"`
	DailyCheckManagementId uint `json:"dailycheckmanagementId`
	RepeatBy string `json:"repeatby"`
	CloneTemplateId uint `json:templateid`

	CloneTemplate *CloneTemplate `json:"CloneTemplate" gorm:"foreignKey:CloneTemplateId;references:Id"`
}

func (c *CloneDM)TableName()string{
	return "CloneDM"
}