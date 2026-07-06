package handler

import (
	"myproject/internal/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type TaskHandler struct {
	TaskModel models.TaskModel
}

func NewTaskHandler(tModels models.TaskModel) *TaskHandler {
	return &TaskHandler{
		TaskModel: tModels,
	}
}

func (th *TaskHandler) CreateTask(c *gin.Context) {
	var Task models.Task
	if err := c.ShouldBind(&Task); err != nil {
		c.JSON(http.StatusBadRequest, err.Error())
		return
	}
	err := th.TaskModel.Create(&Task)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, Task)
}
func (th *TaskHandler) TasksList(c *gin.Context) {
	Tasks, err := th.TaskModel.ListTasks()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, Tasks)
}
func (th *TaskHandler) TaskById(c *gin.Context) {
	TaskId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	Task, err := th.TaskModel.GetTaskById(TaskId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, Task)

}
func (th *TaskHandler) TaskUpdate(c *gin.Context) {
	TaskId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	oldTask, err := th.TaskModel.GetTaskById(TaskId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	var input models.Task
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	oldTask.Title = input.Title
	oldTask.Description = input.Description
	oldTask.Complate = input.Complate

	c.JSON(http.StatusOK, oldTask)
}

func (th *TaskHandler) DeleteTask(c *gin.Context) {
	TaskId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
	err = th.TaskModel.Delete(TaskId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusNoContent, "Deleted")
}
