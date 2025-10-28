package Controller

import (
	"albumgolang/Config"
	"albumgolang/Models"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetAllUser(c *gin.Context){
	var user []Models.User

	err := Config.DB.Find(&user).Error;
	if err != nil {
		c.AbortWithStatus(http.StatusNotFound)
	} else {
		c.JSON(http.StatusOK, user)
	}
}

func CreateUser(c *gin.Context){

	var user Models.User //จะต้องใส่ pointer ตลอด
	var userptr *Models.User


	userptr = new(Models.User)
	user = *userptr
	user.Name = "halo" 

	// user.Createus()
	// user = new(Models.User) 
	
	c.BindJSON(&user)
	err := Config.DB.Create(&user).Error;
	
	if err != nil{
		fmt.Println(err.Error())
		c.AbortWithStatus(http.StatusNotFound)
	}else {
		c.JSON(http.StatusOK, user)
	}
}

func GetById(c *gin.Context){
	id := c.Params.ByName("id")
	var user *Models.User

	err := Config.DB.Where("id = ?", id).First(&user).Error;
	if err != nil{
		c.AbortWithStatus(http.StatusNotFound)
	} else {
		c.JSON(http.StatusOK, user)
	}
}
