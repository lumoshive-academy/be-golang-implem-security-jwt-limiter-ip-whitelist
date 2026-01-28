package main

import (
	"context"
	"net/http"
	"session-31/utils"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/go-redis/redis/v8"
	"golang.org/x/time/rate"
)

// --- 1. API4: Unrestricted Resource Consumption (Rate Limiting) ---
// This middleware prevents DoS attacks and resource exhaustion by limiting
// the number of requests a user can make within a specific timeframe.
func RateLimiter() gin.HandlerFunc {
	// Defines a limit of 5 requests per second with a burst capacity of 10.
	limiter := rate.NewLimiter(5, 10)
	return func(c *gin.Context) {
		if !limiter.Allow() {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "Rate limit exceeded. Please try again later.",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

// --- 2. API2: Broken Authentication (JWT Validation) ---
// This middleware ensures that the client is authenticated by validating
// the Bearer Token provided in the Authorization header.
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		// TOKEN VALIDATION LOGIC:
		// In a production environment, you would parse the JWT and verify
		// its signature and expiration here.
		if tokenString == "invalid-token" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}

		// EXTRACT CLAIMS:
		// Assuming we extract the "role" and "user_id" from the token claims.
		// For this example, we mock a "user" role.
		c.Set("user_role", "user")
		c.Set("user_id", "12345")
		c.Next()
	}
}

// --- 3. API5: Broken Function Level Authorization (RBAC) ---
// This middleware implements Role-Based Access Control (RBAC) to ensure
// that the authenticated user has the necessary permissions for the specific function.
func RoleAuthorization(requiredRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Retrieve the role stored in the context by AuthMiddleware
		userRole, exists := c.Get("user_role")

		if !exists || userRole != requiredRole {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Access denied: Insufficient permissions for this resource",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

// Middleware untuk memfilter IP atau domain berdasarkan whitelist
func IPWhitelistMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		clientIP := c.ClientIP() // Mendapatkan IP dari client

		rdb := redis.NewClient(&redis.Options{})

		// Periksa apakah IP ada di whitelist Redis
		isWhitelisted, err := rdb.SIsMember(context.Background(), "whitelist", clientIP).Result()
		if err != nil {
			utils.ResponseBadRequest(c, http.StatusInternalServerError, "Internal server error")
			return
		}

		// Jika IP tidak di-whitelist, kembalikan 403 Forbidden
		if !isWhitelisted {
			utils.ResponseBadRequest(c, http.StatusForbidden, "Access denied")
			return
		}

		// Lanjutkan ke handler berikutnya jika diizinkan
		c.Next()
	}
}
