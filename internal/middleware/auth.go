package middleware

import (
	"net/http"
	"strings"

	"fento-be/internal/common/auth"

	"github.com/gin-gonic/gin"
)

// userIDKey is the gin.Context key under which the authenticated user ID is stored.
const userIDKey = "userID"

// RequireAuth returns middleware that rejects requests without a valid
// "Authorization: Bearer <token>" header. On success it stores the user ID
// in the context so downstream handlers can read it via UserID(c).
func RequireAuth(tokens *auth.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing or malformed token"})
			return
		}

		claims, err := tokens.Verify(parts[1])
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			return
		}

		c.Set(userIDKey, claims.UserID)
		c.Next()
	}
}

// UserID returns the authenticated user ID set by RequireAuth.
// The bool is false if the request did not pass through RequireAuth.
func UserID(c *gin.Context) (uint, bool) {
	v, ok := c.Get(userIDKey)
	if !ok {
		return 0, false
	}
	id, ok := v.(uint)
	return id, ok
}
