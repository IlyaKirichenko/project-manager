package controllers

import (
	"my-api/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CreateProjectRequest struct {
	NameProject string `json:"name_project" binding:"required"`
	Description string `json:"description_project"`
	Deadline    string `json:"deadline" binding:"required"`
}

func CreateProjectHandler(c *gin.Context) {
	var newProject CreateProjectRequest

	if err := c.ShouldBindJSON(&newProject); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.MustGet("userID").(int)

	createNewProject, err := models.CreateProject(userID, newProject.NameProject, newProject.Description, newProject.Deadline)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, createNewProject)
}

func UpdateProjectHandler(c *gin.Context) {
	projectID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный id проекта"})
		return
	}

	var project models.Project
	if err := c.ShouldBindJSON(&project); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if project.Name_project == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Укажите название проекта"})
		return
	}
	if project.Deadline == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Укажите срок сдачи"})
		return
	}

	requesterID := c.MustGet("userID").(int)
	if err := models.UpdateProject(projectID, requesterID, project.Name_project, project.Description, project.Deadline); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Проект обновлён"})
}

func GetUserProjectsHandler(c *gin.Context) {
	userID, ok := c.MustGet("userID").(int)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Вы не авторизованы"})
		return
	}
	projects, err := models.GetProjectsByUserID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, projects)
}

func GetProjectUsersHandler(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный id"})
		return
	}

	requesterID := c.MustGet("userID").(int)
	isAdmin := c.MustGet("isAdmin").(bool)

	users, err := models.GetProjectUsers(id, requesterID, isAdmin)
	if err != nil {
		if err.Error() == "Нет доступа к проекту" {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, users)
}

func AddProjectUserHandler(c *gin.Context) {
	projectID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный id проекта"})
		return
	}

	var user models.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if user.Email == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Укажите email"})
		return
	}

	requesterID := c.MustGet("userID").(int)
	if err := models.AddUserToProject(projectID, requesterID, user.Email); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Участник добавлен"})
}

func DeleteProjectHandler(c *gin.Context) {
	projectID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный id проекта"})
		return
	}

	userID := c.MustGet("userID").(int)
	if err := models.DeleteProject(projectID, userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Проект удалён"})
}

func RemoveProjectUserHandler(c *gin.Context) {
	projectID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный id проекта"})
		return
	}

	targetUserID, err := strconv.Atoi(c.Param("userId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный id пользователя"})
		return
	}

	requesterID := c.MustGet("userID").(int)
	if err := models.RemoveUserFromProject(projectID, targetUserID, requesterID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Участник удалён"})
}
