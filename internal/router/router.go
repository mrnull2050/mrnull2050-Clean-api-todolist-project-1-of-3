package router

import (
	"myproject/internal/handler"

	"github.com/gin-gonic/gin"
)

type UserRouter struct {
	handler handler.UserHandler
}

func NewUserRouter(handler handler.UserHandler) *UserRouter {
	return &UserRouter{
		handler: handler,
	}
}

func (ur *UserRouter) Serve() {
	router := gin.Default()
	router.Use(gin.Logger(), gin.Recovery())

	v1 := router.Group("/api/v1")
	{
		v1.GET("/user/test", func(ctx *gin.Context) {
			ctx.JSON(200, "everything is ok")
		})
		v1.POST("/user/register", ur.handler.RegisterUser)
		v1.PUT("/user/update/:id", ur.handler.UpdateUser)
		v1.GET("/users", ur.handler.GetAll)
		v1.GET("/user/:id", ur.handler.GetUserById)
		v1.DELETE("/user/:id", ur.handler.DeleteUser)
		v1.POST("/user/:id/todo")
		v1.PUT("/user/:id/todo")
		v1.DELETE("/user/:id/todo")
		v1.GET("/user/:id/todo")
	}
	router.Run(":8080")
}
