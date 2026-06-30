# Docker API Native

## Présentation

Docker API Native est une API REST développée en Go avec le framework Gin permettant de gérer des projets Docker.

L'application permet de :

- créer des projets Docker
- gérer plusieurs services
- déployer automatiquement les conteneurs
- superviser leur état
- supprimer un déploiement
- gérer plusieurs serveurs Docker
- gérer le scaling (plusieurs réplicas)
- configurer des variables d'environnement
- monter des volumes
- ajouter des labels
- connecter des conteneurs à des réseaux Docker
- injecter des secrets

Le stockage des projets est réalisé sous forme de fichiers JSON.

---

# Technologies

- Go
- Gin
- Docker SDK for Go
- Docker Engine
- JSON

---

# Installation

Cloner le projet :

```bash
git clone <url-du-projet>
```

Entrer dans le dossier :

```bash
cd docker-api
```

Installer les dépendances :

```bash
go mod tidy
```

---

# Lancer le projet

```bash
go run .
```

L'API démarre sur :

```
http://localhost:8080
```

---

# Lancer avec Docker

Construire l'image :

```bash
docker build -t docker-api .
```

Lancer le conteneur :

```bash
docker run -p 8080:8080 \
-v /var/run/docker.sock:/var/run/docker.sock \
docker-api
```

---

# Structure du projet

```
docker-api/
│
├── data/
│   ├── projects.json
│   └── servers.json
│
├── handlers/
│   ├── deployment.go
│   ├── projects.go
│   └── servers.go
│
├── models/
│   ├── project.go
│   └── server.go
│
├── main.go
├── go.mod
├── Dockerfile
└── README.md
```

---

# Fonctionnalités

## Phase 1

- Création de projets
- Lecture des projets
- Déploiement Docker
- Variables d'environnement
- Volumes
- Vérification de l'état d'un déploiement
- Suppression d'un déploiement

---

## Phase 2

- Gestion de plusieurs serveurs Docker
- Sélection du serveur de déploiement
- Scaling (plusieurs réplicas)
- Suppression compatible avec le scaling
- Supervision compatible avec le scaling

---

## Phase 3

- Labels Docker
- Réseaux Docker
- Secrets

---

# Routes disponibles

## Healthcheck

```
GET /health
```

---

## Projets

Créer un projet

```
POST /projects
```

Lister les projets

```
GET /projects
```

Obtenir un projet

```
GET /projects/:id
```

Déployer

```
POST /projects/:id/deploy
```

Déployer sur un serveur

```
POST /projects/:id/deploy?server=local
```

Statut

```
GET /projects/:id/status
```

Supprimer le déploiement

```
DELETE /projects/:id/deploy
```

---

## Serveurs

Lister

```
GET /servers
```

Créer

```
POST /servers
```

---

# Exemple complet de projet

```json
{
    "id": "demo",
    "name": "Projet Démo",
    "services": [
        {
            "name": "nginx",
            "image": "nginx:latest",
            "replicas": 3,
            "env": [
                "APP_ENV=dev"
            ],
            "volumes": [
                "C:/Users/cmoue/Downloads/docker-api/html:/usr/share/nginx/html"
            ],
            "labels": {
                "project": "demo",
                "environment": "dev"
            },
            "networks": [
                "demo-network"
            ],
            "secrets": {
                "API_KEY": "123456",
                "DB_PASSWORD": "password"
            }
        }
    ]
}
```

---

# Exemple de création

```powershell
curl -Method POST http://localhost:8080/projects `
-Headers @{ "Content-Type" = "application/json" } `
-Body '{
    "id":"demo",
    "name":"Projet Démo",
    "services":[
        {
            "name":"nginx",
            "image":"nginx:latest",
            "replicas":2
        }
    ]
}' `
-UseBasicParsing
```

---

# Déploiement

```powershell
curl -Method POST "http://localhost:8080/projects/demo/deploy?server=local" -UseBasicParsing
```

---

# Vérification du statut

```powershell
curl http://localhost:8080/projects/demo/status -UseBasicParsing
```

---

# Suppression

```powershell
curl -Method DELETE http://localhost:8080/projects/demo/deploy -UseBasicParsing
```

---

# Fonctionnement

Chaque projet est enregistré dans un fichier JSON.

Lors du déploiement :

- les images Docker sont téléchargées automatiquement si nécessaire ;
- les conteneurs sont créés ;
- les variables d'environnement sont injectées ;
- les volumes sont montés ;
- les labels sont appliqués ;
- les réseaux sont créés et associés si nécessaire ;
- les secrets sont injectés sous forme de variables d'environnement ;
- les conteneurs sont démarrés.

Le système supporte plusieurs serveurs Docker. Dans le cadre de ce projet, les serveurs configurés utilisent le moteur Docker local.

Le système supporte également le scaling grâce au champ **replicas**, permettant de lancer plusieurs instances d'un même service.

---

# Auteur

Projet réalisé dans le cadre du module **Développement Linux Natif**.

Développé en **Go** avec **Gin** et le **Docker SDK**.