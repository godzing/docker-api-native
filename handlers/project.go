package handlers

import (
	"encoding/json"
	"net/http"
	"os"

	"docker-api/models"

	"github.com/gin-gonic/gin"
)

const dataFile = "data/projects.json"

func readProjects() ([]models.Project, error) {
	file, err := os.ReadFile(dataFile)
	if err != nil {
		return nil, err
	}

	var projects []models.Project
	err = json.Unmarshal(file, &projects)

	return projects, err
}

func saveProjects(projects []models.Project) error {
	data, err := json.MarshalIndent(projects, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(dataFile, data, 0644)
}

func GetProjects(c *gin.Context) {
	projects, err := readProjects()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de lire les projets"})
		return
	}

	c.JSON(http.StatusOK, projects)
}

func CreateProject(c *gin.Context) {
	var newProject models.Project

	if err := c.ShouldBindJSON(&newProject); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "JSON invalide"})
		return
	}

	projects, err := readProjects()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de lire les projets"})
		return
	}

	projects = append(projects, newProject)

	if err := saveProjects(projects); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible d'enregistrer le projet"})
		return
	}

	c.JSON(http.StatusCreated, newProject)
}

func GetProjectByID(c *gin.Context) {
	id := c.Param("id")

	projects, err := readProjects()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de lire les projets"})
		return
	}

	for _, project := range projects {
		if project.ID == id {
			c.JSON(http.StatusOK, project)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Projet non trouvé"})
}