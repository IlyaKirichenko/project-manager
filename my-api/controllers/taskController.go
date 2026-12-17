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

	createNewTask, err := models.CreateTask(userID, newTask.IdProject, newTask.IdUser, newTask.IdState, newTask.NameTask, newTask.Description)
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

	if err := models.UpdateTask(taskID, userID, task.Id_user, task.Name_task, task.Description); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Задача обновлена"})
}

func GetTaskByIDHandler(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный id"})
		return
	}

	requesterID := c.MustGet("userID").(int)
	isAdmin := c.MustGet("isAdmin").(bool)

	task, err := models.GetTaskByID(id, requesterID, isAdmin)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Задача не найдена"})
		return
	}
	if err != nil {
		if err.Error() == "Нет доступа к задаче" {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, task)
}

func GetProjectTaskHandler(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный id"})
		return
	}

	requesterID := c.MustGet("userID").(int)
	isAdmin := c.MustGet("isAdmin").(bool)

	stateID := c.Query("state")
	userID := c.Query("user")
	date := c.Query("date")
	search := c.Query("search")

	tasks, err := models.GetTaskByProjectID(id, requesterID, isAdmin, stateID, userID, date, search)
	if err != nil {
		if err.Error() == "Проект не найден" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if err.Error() == "Нет доступа к проекту" {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, tasks)
}

func UpdateTaskStateHandler(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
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

	if err := models.UpdateTaskState(id, userID, task.Id_state); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Статус обновлен"})
}

func DeleteTaskHandler(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный id"})
		return
	}

	userID := c.MustGet("userID").(int)

	if err := models.DeleteTask(id, userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Задача удалена"})
}
