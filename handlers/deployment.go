package handlers

import (
	"context"
	"io"
	"net/http"
	"strings"
	"fmt"

	"docker-api/models"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/mount"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/client"
	"github.com/gin-gonic/gin"
)

func DeployProject(c *gin.Context) {
	projectID := c.Param("id")
	serverID := c.DefaultQuery("server", "local")

	projects, err := readProjects()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de lire les projets"})
		return
	}

	var project *models.Project

	for i := range projects {
		if projects[i].ID == projectID {
			project = &projects[i]
			break
		}
	}

	if project == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Projet non trouvé"})
		return
	}

	servers, err := readServers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de lire les serveurs"})
		return
	}

	var selectedServer *models.Server

	for i := range servers {
		if servers[i].ID == serverID {
			selectedServer = &servers[i]
			break
		}
	}

	if selectedServer == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Serveur introuvable"})
		return
	}

	ctx := context.Background()

	var cli *client.Client

	if selectedServer.Address == "local" || selectedServer.Address == "unix:///var/run/docker.sock" {
			cli, err = client.NewClientWithOpts(
			client.FromEnv,
			client.WithAPIVersionNegotiation(),
		)
	} else {
		cli, err = client.NewClientWithOpts(
			client.WithHost(selectedServer.Address),
			client.WithAPIVersionNegotiation(),
		)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Impossible de créer le client Docker",
		})
		return
	}

	var createdContainers []string

	for _, service := range project.Services {

		if service.Replicas <= 0 {
			service.Replicas = 1
		}

		for _, networkName := range service.Networks {
				_, err := cli.NetworkCreate(ctx, networkName, network.CreateOptions{
					Driver: "bridge",
				})

				if err != nil && !strings.Contains(err.Error(), "already exists") {
					c.JSON(http.StatusInternalServerError, gin.H{
						"error":   "Impossible de créer le réseau",
						"details": err.Error(),
					})
					return
				}
		}

		for replica := 1; replica <= service.Replicas; replica++ {

			reader, err := cli.ImagePull(ctx, service.Image, image.PullOptions{})
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de télécharger l'image " + service.Image})
				return
			}
			io.Copy(io.Discard, reader)

			containerName := fmt.Sprintf(
				"%s-%s-%d",
				project.ID,
				service.Name,
				replica,
			)

			var mounts []mount.Mount

			for _, volume := range service.Volumes {
				index := strings.LastIndex(volume, ":/")

				if index != -1 {
					source := volume[:index]
					target := volume[index+1:]

					mounts = append(mounts, mount.Mount{
						Type:   mount.TypeBind,
						Source: source,
						Target: target,
					})
				}
			}

			envVars := service.Env

			for key, value := range service.Secrets {
				envVars = append(envVars, key+"="+value)
			}

			resp, err := cli.ContainerCreate(
				ctx,
				&container.Config{
					Image:  service.Image,
					Env:    envVars,					
					Labels: service.Labels,
				},
				&container.HostConfig{
					Mounts: mounts,
				},
				nil,
				nil,
				containerName,
			)

			if err != nil {
				if strings.Contains(err.Error(), "Conflict") {
					c.JSON(http.StatusConflict, gin.H{"error": "Le conteneur existe déjà"})
					return
				}

				c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de créer le conteneur"})
				return
			}

			if err := cli.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de démarrer le conteneur"})
				return
			}

			for _, networkName := range service.Networks {
				err := cli.NetworkConnect(ctx, networkName, resp.ID, nil)

				if err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{
						"error":   "Impossible de connecter le conteneur au réseau",
						"details": err.Error(),
					})
					return
				}
			}

			createdContainers = append(createdContainers, containerName)
		}
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":    "Déploiement terminé",
		"project":    project.ID,
		"containers": createdContainers,
	})
}

func GetProjectStatus(c *gin.Context) {
	projectID := c.Param("id")

	projects, err := readProjects()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de lire les projets"})
		return
	}

	var project *models.Project

	for i := range projects {
		if projects[i].ID == projectID {
			project = &projects[i]
			break
		}
	}

	if project == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Projet non trouvé"})
		return
	}

	ctx := context.Background()

	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de créer le client Docker"})
		return
	}

	containers, err := cli.ContainerList(ctx, container.ListOptions{
		All: true,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Impossible de lister les conteneurs",
			"details": err.Error(),
		})
		return
	}

	runningCount := 0
	totalContainers := 0

	for _, service := range project.Services {
		if service.Replicas <= 0 {
			service.Replicas = 1
		}

		for replica := 1; replica <= service.Replicas; replica++ {
			containerName := fmt.Sprintf(
				"/%s-%s-%d",
				project.ID,
				service.Name,
				replica,
			)

			totalContainers++

			for _, cont := range containers {
				for _, name := range cont.Names {
					if name == containerName && cont.State == "running" {
						runningCount++
					}
				}
			}
		}
	}

	status := "not-running"

	if runningCount == totalContainers {
		status = "running"
	} else if runningCount > 0 {
		status = "partially-running"
	}

	c.JSON(http.StatusOK, gin.H{
		"project": project.ID,
		"status":  status,
		"running": runningCount,
		"total":   totalContainers,
	})
}

func DeleteDeployment(c *gin.Context) {
	projectID := c.Param("id")

	projects, err := readProjects()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de lire les projets"})
		return
	}

	var project *models.Project

	for i := range projects {
		if projects[i].ID == projectID {
			project = &projects[i]
			break
		}
	}

	if project == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Projet non trouvé"})
		return
	}

	ctx := context.Background()

	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de créer le client Docker"})
		return
	}

	var deletedContainers []string

	for _, service := range project.Services {

		if service.Replicas <= 0 {
			service.Replicas = 1
		}

		for replica := 1; replica <= service.Replicas; replica++ {

			containerName := fmt.Sprintf(
				"%s-%s-%d",
				project.ID,
				service.Name,
				replica,
			)

			err := cli.ContainerRemove(ctx, containerName, container.RemoveOptions{
				Force: true,
			})

			if err != nil {
				continue
			}

			deletedContainers = append(deletedContainers, containerName)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message":    "Déploiement supprimé",
		"project":    project.ID,
		"containers": deletedContainers,
	})
}