package models

type Service struct {
	Name     string            `json:"name"`
	Image    string            `json:"image"`
	Port     string            `json:"port"`
	Env      []string          `json:"env"`
	Volumes  []string          `json:"volumes"`
	Replicas int               `json:"replicas"`
	Labels   map[string]string `json:"labels"`
	Networks []string          `json:"networks"`
	Secrets  map[string]string `json:"secrets"`
}

type Project struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Services []Service `json:"services"`
}