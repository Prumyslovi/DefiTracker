package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"defitracker/internal/infrastructure/security"
)

func NewRouter(
	pool *pgxpool.Pool,
	tokenManager *security.TokenManager,
	authHandler *AuthHandler,
) *gin.Engine {
	router := gin.New()

	// Не доверяем заголовкам X-Forwarded-For от произвольных прокси.
	if err := router.SetTrustedProxies(nil); err != nil {
		panic(err)
	}

	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	router.GET("/health/live", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "alive",
		})
	})

	router.GET("/health/ready", func(c *gin.Context) {
		if err := pool.Ping(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status": "not ready",
				"error":  "database unavailable",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":   "ready",
			"database": "connected",
		})
	})

	api := router.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/login", authHandler.Login)
			auth.GET(
				"/me",
				AuthMiddleware(tokenManager),
				authHandler.CurrentUser,
			)
		}
	}

	return router
}
