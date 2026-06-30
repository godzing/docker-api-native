package handlers

import (
	"encoding/json"
	"net/http"
	"os"

	"docker-api/models"

	"github.com/gin-gonic/gin"
)

const serversFile = "data/servers.json"

func readServers() ([]models.Server, error) {
	file, err := os.ReadFile(serversFile)
	if err != nil {
		return nil, err
	}

	var servers []models.Server
	err = json.Unmarshal(file, &servers)

	return servers, err
}

func saveServers(servers []models.Server) error {
	data, err := json.MarshalIndent(servers, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(serversFile, data, 0644)
}

func GetServers(c *gin.Context) {
	servers, err := readServers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de lire les serveurs"})
		return
	}

	c.JSON(http.StatusOK, servers)
}

func CreateServer(c *gin.Context) {
	var newServer models.Server

	if err := c.ShouldBindJSON(&newServer); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "JSON invalide"})
		return
	}

	servers, err := readServers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de lire les serveurs"})
		return
	}

	servers = append(servers, newServer)

	if err := saveServers(servers); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible d'enregistrer le serveur"})
		return
	}

	c.JSON(http.StatusCreated, newServer)
}