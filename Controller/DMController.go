package Controller

import (
	"albumgolang/Models"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Save(context *gin.Context){
	// var day *Models.DailyCheckManage
	var daily Models.DailyCheckManage
	context.BindJSON(&daily)
	fmt.Println(daily)
	if err := daily.Save()
	err != nil{
		fmt.Println(err.Error())
		context.AbortWithStatus(http.StatusNotFound)
	} else{
		context.JSON(http.StatusOK,daily)
	}
}