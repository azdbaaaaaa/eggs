package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"screenplay/internal/pkg/http"
	"screenplay/internal/service"
)

// ProjectHandler exposes project-related HTTP endpoints.
type ProjectHandler struct {
	projectSvc *service.ProjectService
}

// NewProjectHandler creates a new ProjectHandler.
func NewProjectHandler(projectSvc *service.ProjectService) *ProjectHandler {
	return &ProjectHandler{projectSvc: projectSvc}
}

// RegisterRoutes registers project routes under the given router group.
func (h *ProjectHandler) RegisterRoutes(r *gin.RouterGroup) {
	r.GET("/projects", h.ListProjects)
	r.POST("/projects", h.CreateProject)
}

// ListProjects is a placeholder for listing projects.
// TODO: implement team/owner scoping and pagination.
func (h *ProjectHandler) ListProjects(c *gin.Context) {
	// Placeholder implementation
	c.Status(http.StatusNotImplemented)
}

// CreateProject handles POST /projects.
// TODO: bind request body & use authenticated user/team IDs.
func (h *ProjectHandler) CreateProject(c *gin.Context) {
	// For now, just return a stub response.
	httpx.OK(c, gin.H{"message": "create project not implemented yet"})
}

