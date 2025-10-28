package Models



type User struct {
	Id       uint   `json:"Id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Address  string `json:"address"`
	Username string `json:"username"`
	Password string `json:"password"`
}

// type Adapter struct {
// 	instance *Adapter
// }

// var globalAdapter *Adapter

// func (adapter Adapter) Getintance() () {
// 	if globalAdapter == nil {
// 		globalAdapter = new(Adapter)
// 	}
	
// 	return 
// }



func (b *User) TableName() string {
	return "user"
}
