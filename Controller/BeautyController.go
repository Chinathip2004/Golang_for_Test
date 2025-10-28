package Controller

import (
	Models "albumgolang/Model"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func SaveComp(context *gin.Context) {
	fmt.Println("---------------")
	var Comp *Models.ComponentTest

	

	if err := Comp.Create(); err != nil {
		fmt.Println("HaloTest")
		fmt.Println(err.Error())
		context.AbortWithStatus(http.StatusNotFound)
		return
	}else {
		context.JSON(http.StatusOK, Comp)
	}
	

}
