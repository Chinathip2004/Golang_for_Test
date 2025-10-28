package Routes

import (
	"albumgolang/Controller"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	grp := r.Group("/api")
	{
		grp.GET("user", Controller.GetAllUser)
		grp.POST("create", Controller.CreateUser)
	}
	tempRoute := r.Group("/api/template")
	{
		tempRoute.POST("create", Controller.CreateTemplate)
		tempRoute.GET("getby/:id", Controller.GetByIdTemplate)
		tempRoute.GET("getall", Controller.GetAllTemplate)
		tempRoute.GET("duplicate/:id", Controller.Duplicate)
		tempRoute.POST("component", Controller.Test)
		tempRoute.POST("test", Controller.Test)
		tempRoute.DELETE("Delete/:id", Controller.Deletetem)
	}
	dailyRoute := r.Group("/api/dailycheckmanagement")
	{
		dailyRoute.PUT("save", Controller.Save)
	}
	testRoute := r.Group("/api/test")
	{
		testRoute.GET("com", Controller.SaveComp)
		testRoute.GET("", Controller.Testtype)
	}
	return r
}
