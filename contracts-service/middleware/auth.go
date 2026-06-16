package middleware

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
)

// UserInfo — ответ от /api/auth/me/
type UserInfo struct {
	ID             int    `json:"id"`
	Username       string `json:"username"`
	Email          string `json:"email"`
	Role           string `json:"role"`
	CompanyID      *int   `json:"company"`
	IsSelfEmployed bool   `json:"is_self_employed"`
}

// Auth проксирует Bearer-токен в auth-сервис и кладёт UserInfo в контекст.
func Auth(authServiceURL string) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			return
		}

		req, err := http.NewRequest(http.MethodGet, authServiceURL+"/api/auth/me/", nil)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}
		req.Header.Set("Authorization", token)

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Auth service unavailable"})
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			return
		}

		body, _ := io.ReadAll(resp.Body)

		var user UserInfo
		if err := json.Unmarshal(body, &user); err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse user info"})
			return
		}

		c.Set("user", user)
		c.Next()
	}
}

// AdminOnly пускает только роль admin.
func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		user, err := GetUser(c)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}
		if user.Role != "admin" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Admin access required"})
			return
		}
		if user.CompanyID == nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "User is not associated with a company"})
			return
		}
		c.Next()
	}
}

// GetUser достаёт UserInfo из gin-контекста.
func GetUser(c *gin.Context) (UserInfo, error) {
	raw, exists := c.Get("user")
	if !exists {
		return UserInfo{}, fmt.Errorf("user not in context")
	}
	user, ok := raw.(UserInfo)
	if !ok {
		return UserInfo{}, fmt.Errorf("invalid user type in context")
	}
	return user, nil
}
