package user

import "github.com/gin-gonic/gin"

// RegisterRoutes mounts the user routes on the given router group.
// authMiddleware protects the routes that require a logged-in user.
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	users := rg.Group("/users")
	{
		users.POST("", h.Create)
		users.GET("", h.List)
		users.GET("/:id", h.GetByID)
		users.PUT("/:id", h.Update)
		users.DELETE("/:id", h.Delete)
	}

	// Protected: requires a valid JWT.
	rg.GET("/me", authMiddleware, h.Me)
}
