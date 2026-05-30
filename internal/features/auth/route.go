package auth

import "github.com/gin-gonic/gin"

// RegisterRoutes mounts the public auth routes on the given router group.
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	a := rg.Group("/auth")
	{
		a.POST("/register", h.Register)
		a.POST("/login", h.Login)
	}
}
