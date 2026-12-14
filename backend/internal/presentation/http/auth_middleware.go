package http

import (
"strings"

"github.com/gin-gonic/gin"

"defitracker/internal/infrastructure/security"
)

func AuthMiddleware(tokenManager *security.TokenManager) gin.HandlerFunc {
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

c.Set("user_id", claims.Subject)
c.Set("user_role", claims.Role)

c.Next()
}
}
