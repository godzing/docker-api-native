package main

import (
	"net/http"

	"docker-api/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	r.GET("/projects", handlers.GetProjects)
	r.POST("/projects", handlers.CreateProject)
	r.GET("/projects/:id", handlers.GetProjectByID)
	r.POST("/projects/:id/deploy", handlers.DeployProject)
	r.GET("/projects/:id/status", handlers.GetProjectStatus)
	r.DELETE("/projects/:id/deploy", handlers.DeleteDeployment)

	r.GET("/servers", handlers.GetServers)
	r.POST("/servers", handlers.CreateServer)

	r.Run(":8080")
}