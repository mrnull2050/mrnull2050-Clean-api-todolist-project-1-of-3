package handler

import "myproject/internal/models"

type Handlers struct {
	models models.Models
	User   UserHandler
	Task   TaskHandler
}

func NewHandler(models models.Models, user UserHandler, task TaskHandler) *Handlers {
	return &Handlers{
		models: models,
		User:   user,
		Task:   task,
	}
}
