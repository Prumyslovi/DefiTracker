package http

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"defitracker/internal/infrastructure/security"
)

func AuthMiddleware(tokenManager *security.TokenManager, pools ...*pgxpool.Pool) gin.HandlerFunc {
return func(c *gin.Context) {
authHeader := c.GetHeader("Authorization")

parts := strings.Fields(authHeader)
if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
c.AbortWithStatusJSON(401, gin.H{
"error": "authorization token is required",
})
return
}

claims, err := tokenManager.ValidateAccessToken(parts[1])
if err != nil {
c.AbortWithStatusJSON(401, gin.H{
"error": "invalid or expired access token",
})
return
}

role := claims.Role
if len(pools) > 0 && pools[0] != nil {
	var active bool
	err := pools[0].QueryRow(c.Request.Context(), `
		SELECT role::text, is_active FROM users WHERE id=$1
	`, claims.Subject).Scan(&role, &active)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !active) {
		c.AbortWithStatusJSON(401, gin.H{"error": "account is unavailable"})
		return
	}
	if err != nil {
		c.AbortWithStatusJSON(503, gin.H{"error": "authentication service unavailable"})
		return
	}
}
c.Set("user_id", claims.Subject)
c.Set("user_role", role)

c.Next()
}
}
