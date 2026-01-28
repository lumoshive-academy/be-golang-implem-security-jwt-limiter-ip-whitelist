package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// Global Middleware: Apply Rate Limiting to all routes (API4)
	r.Use(RateLimiter())

	api := r.Group("/api/v1")
	{
		// Public Route: Accessible by anyone
		api.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "up"})
		})

		// Protected Routes: Require Authentication (API2)
		authorized := api.Group("/")
		authorized.Use(AuthMiddleware())
		{
			authorized.GET("/profile", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{"message": "Accessing sensitive profile data"})
			})

			// Administrative Routes: Require specific Role (API5)
			admin := authorized.Group("/admin")
			admin.Use(RoleAuthorization("admin"))
			{
				admin.DELETE("/users/:id", func(c *gin.Context) {
					c.JSON(http.StatusOK, gin.H{"message": "Resource deleted successfully by admin"})
				})
			}
		}
	}

	r.Run(":8080")
}
