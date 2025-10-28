package Models

import (
	"albumgolang/Config"
	"fmt"
)

type UserMetadata struct {
	*User
	*Template
}

func (u *UserMetadata) Test() {
	
}

func (user User) Createus() (err error){
	//this is Constructor
	//  u := new(userMetadata)
	//  u.User()
	return 
}

//Create User Method
// func Create(user *User) (err error) {
// 	if err = Config.DB.Create(user).Error;
// 	err != nil {
// 		return err
// 	}
// 	return nil
// }

//GetAll User
// func GetAll(user *[]User) (err error) {
// 	if err = Config.DB.Find(user).Error;
// 	err != nil{
// 		return err
// 	}
// 	return nil
// }

//GetById Method
func GetById(user *User, id int) (err error) {
	if err = Config.DB.Where("id = ?", id).First(user).Error;
	err != nil {
		return err
	}
	return nil
}

//Update Method
func UpdateUser(user *User, id string) (err error) {
	fmt.Println(user)
	Config.DB.Save(user)
	return nil
}

//Delete Method
func DeleteUser(user *User, id string) (err error) {
	Config.DB.Where("id = ?", id).Delete(user)
	return nil
}