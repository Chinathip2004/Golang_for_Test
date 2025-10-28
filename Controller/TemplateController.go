package Controller

import (
	"albumgolang/Config"
	"albumgolang/Models"

	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateTemplate(context *gin.Context) {
	var template *Models.Template

	var temp Models.Template
	
	
	context.BindJSON(&temp)
	fmt.Println(temp)

	if err := template.CreateTemp(&temp); err != nil {
		fmt.Println(err.Error())
		context.AbortWithStatus(http.StatusNotFound)
	} else {
		
		context.JSON(http.StatusOK, temp)
	}
}

func GetAllTemplate(context *gin.Context) {
	var template *[]Models.Template
	var adapter *Config.DBAdapter
	adapter = adapter.GetAdapterInstance()

	err := adapter.Find(&template,"Checklists")

	if err != nil {
		context.AbortWithStatus(http.StatusNotFound)
	} else {
		
		context.JSON(http.StatusOK, template)
	}
}

func GetByIdTemplate(context *gin.Context) {

	id := context.Params.ByName("id")
	var template Models.Template

	err := template.GetByIdTemp(&template, id)

	if err != nil {
		fmt.Println(err.Error())
		context.AbortWithStatus(http.StatusNotFound)

	} else {
		fmt.Println(template)
		context.JSON(http.StatusOK, template)

	}

}

func Duplicate(context *gin.Context) {
	var adapter *Config.DBAdapter
	adapter = adapter.GetAdapterInstance()
	var template Models.Template
	id := context.Params.ByName("id")
	
	err := adapter.GetById(template,id)
	

	if err != nil {
		fmt.Println(err.Error())
		context.AbortWithStatus(http.StatusNotFound)
	} else {
		template.Duplicate(&template)
		context.JSON(http.StatusOK, template)
	}
}

// ------------test------------//
func Test(context *gin.Context) {
	var com *Models.Component
	
	fmt.Println(com)

	context.BindJSON(&com)

	if err := com.CreateBanner()
	err != nil {
		fmt.Println(err.Error())
		context.AbortWithStatus(http.StatusNotFound)
	} else {
		context.JSON(http.StatusOK, com)
	}

}

func Deletetem(context *gin.Context){
	id := context.Params.ByName("id")
	var temp *Models.Template
	var template Models.Template

	temp.GetByIdTemp(&template,id)

	if err := temp.DeleteTemp(&template)
	err != nil {
		fmt.Println(err.Error());
		context.AbortWithStatus(http.StatusNotFound)
	}else {
		context.JSON(http.StatusOK,template)
	}
}
