package Controller

import (
	"albumgolang/Models"

	"github.com/gin-gonic/gin"
)

func Testtype(context *gin.Context){
	daily := &Models.Monthy{}
	
	daily.Testtype()
}