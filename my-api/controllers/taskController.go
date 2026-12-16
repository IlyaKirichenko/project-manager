package controllers

import (
	"database/sql"
	"my-api/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CreateTaskRequest struct {
	IdProject   int    `json:"id_project" binding:"required"`
	IdUser      int    `json:"id_user" binding:"required"`
	NameTask    string `json:"name_task" binding:"required"`
	IdState     int    `json:"id_state" binding:"required"`
	Description string `json:"description"`
}

func CreateTaskHandler(c *gin.Context) {
	var newTask CreateTaskRequest

	if err := c.ShouldBindJSON(&newTask); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.MustGet("userID").(int)
	isAdmin := c.MustGet("isAdmin").(bool)

	createNewTask, err := models.CreateTask(userID, isAdmin, newTask.IdProject, newTask.IdUser, newTask.IdState, newTask.NameTask, newTask.Description)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, createNewTask)
}

func UpdateTaskHandler(c *gin.Context) {
	taskID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный id"})
		return
	}

	var task models.Task
	if err := c.ShouldBindJSON(&task); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if task.Name_task == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Укажите название задачи"})
		return
	}
	if task.Id_user == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Укажите исполнителя"})
		return
	}

	userID := c.MustGet("userID").(int)
	isAdmin := c.MustGet("isAdmin").(bool)

	if err := models.UpdateTask(taskID, userID, isAdmin, task.Id_user, task.Name_task, task.Description); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Задача обновлена"})
}

func GetTaskByIDHandler(c *gin.Context) {

	idTask := c.Param("id")

	id, err := strconv.Atoi(idTask)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный id"})
		return
	}
	task, err := models.GetTaskByID(id)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Задача не найдена"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, task)
}

func GetProjectTaskHandler(c *gin.Context) {
	idProject := c.Param("id")

	id, err := strconv.Atoi(idProject)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный id"})
		return
	}

	stateID := c.Query("state")
	userID := c.Query("user")
	date := c.Query("date")

	tasks, err := models.GetTaskByProjectID(id, stateID, userID, date)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, tasks)
}

func UpdateTaskStateHandler(c *gin.Context) {

	idTask := c.Param("id")

	id, err := strconv.Atoi(idTask)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный id"})
		return
	}

	var task models.Task

	if err := c.ShouldBindJSON(&task); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if task.Id_state == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Не указан статус"})
		return
	}

	userID := c.MustGet("userID").(int)
	isAdmin := c.MustGet("isAdmin").(bool)

	if err := models.UpdateTaskState(id, userID, isAdmin, task.Id_state); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Статус обновлен"})
}

func DeleteTaskHandler(c *gin.Context) {
	idTask := c.Param("id")

	id, err := strconv.Atoi(idTask)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный id"})
		return
	}

	userID := c.MustGet("userID").(int)
	isAdmin := c.MustGet("isAdmin").(bool)

	if err := models.DeleteTask(id, userID, isAdmin); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Задача удалена"})
}
