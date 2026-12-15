package main

import (
	"my-api/middleware"
	"my-api/models"

	"my-api/controllers"

	"github.com/gin-gonic/gin"
)

func main() {

	models.InitDB()
	models.InitSchema()
	models.SeedStates()

	router := gin.Default()

	router.Static("/static", "./static")
	router.StaticFile("/", "./static/Login/login.html")

	router.POST("/user", controllers.CreateUserHandler)
	router.POST("/login", controllers.LoginHandler)

	protected := router.Group("/")
	protected.Use(middleware.RequireAuth())
	{
		protected.POST("/logout", controllers.LogoutHandler)
		protected.GET("/me", controllers.MeHandler)
		protected.PUT("/me", controllers.UpdateProfileHandler)
		protected.PUT("/me/password", controllers.ChangePasswordHandler)

		protected.POST("/project", controllers.CreateProjectHandler)
		protected.PUT("/project/:id", controllers.UpdateProjectHandler)
		protected.GET("/project", controllers.GetUserProjectsHandler)
		protected.GET("/project/:id/users", controllers.GetProjectUsersHandler)
		protected.POST("/project/:id/users", controllers.AddProjectUserHandler)
		protected.GET("/project/:id/tasks", controllers.GetProjectTaskHandler)
		protected.DELETE("/project/:id", controllers.DeleteProjectHandler)
		protected.DELETE("/project/:id/users/:userId", controllers.RemoveProjectUserHandler)

		protected.POST("/tasks", controllers.CreateTaskHandler)
		protected.GET("/tasks/:id", controllers.GetTaskByIDHandler)
		protected.PUT("/tasks/:id", controllers.UpdateTaskHandler)
		protected.PATCH("/tasks/:id", controllers.UpdateTaskStateHandler)
		protected.DELETE("/tasks/:id", controllers.DeleteTaskHandler)
	}

	router.Run(":8000")
}
