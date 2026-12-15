package controllers

import (
	"my-api/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type CreateUserRequest struct {
	UserName string `json:"user_name" binding:"required"`
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func CreateUserHandler(c *gin.Context) {
	var newUser CreateUserRequest

	if err := c.ShouldBindJSON(&newUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	createNewUser, err := models.CreateUser(newUser.UserName, newUser.Email, newUser.Password)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, createNewUser)

}

func UpdateProfileHandler(c *gin.Context) {
	var user models.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if user.User_name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Укажите имя пользователя"})
		return
	}
	if user.Email == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Укажите email"})
		return
	}

	userID := c.MustGet("userID").(int)

	if err := models.UpdateUserProfile(userID, user.User_name, user.Email); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Данные профиля обновлены"})
}

func ChangePasswordHandler(c *gin.Context) {
	var data map[string]string
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if data["old_password"] == "" || data["new_password"] == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Заполните все поля пароля"})
		return
	}

	userID := c.MustGet("userID").(int)

	if err := models.UpdateUserPassword(userID, data["old_password"], data["new_password"]); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Пароль успешно изменён"})
}
