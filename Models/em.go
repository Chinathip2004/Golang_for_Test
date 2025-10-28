package Models

type Em struct{
	Id uint `json:"id"`
}

func(e *Em)TableName() string {
	return "em"
}