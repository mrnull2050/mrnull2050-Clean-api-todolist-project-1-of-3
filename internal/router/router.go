package router

import (
	"myproject/internal/handler"

	"github.com/gin-gonic/gin"
)

type Router struct {
	handler handler.Handlers
}

func NewUserRouter(handler handler.Handlers) *Router {
	return &Router{
		handler: handler,
	}
}

func (r *Router) Serve() {
	router := gin.Default()
	router.Use(gin.Logger(), gin.Recovery())

	v1 := router.Group("/api/v1")
	{
		v1.GET("/user/test", func(ctx *gin.Context) {
			ctx.JSON(200, "everything is ok")
		})
		v1.POST("/user/register", r.handler.User.RegisterUser)
		v1.PUT("/user/update/:id", r.handler.User.UpdateUser)
		v1.GET("/users", r.handler.User.GetAll)
		v1.GET("/user/:id", r.handler.User.GetUserById)
		v1.DELETE("/user/:id", r.handler.User.DeleteUser)
		v1.POST("/user/:id/todo", r.handler.Task.CreateTask)
		v1.PUT("/todo/:id", r.handler.Task.TaskUpdate)
		v1.DELETE("/todo/:id", r.handler.Task.DeleteTask)
		v1.GET("/todo/:id", r.handler.Task.TaskById)
		v1.GET("/todos", r.handler.Task.TasksList)

	}
	router.Run(":8080")
}
