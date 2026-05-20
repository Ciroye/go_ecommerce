package server

import (
	"strings"

	"github.com/gin-gonic/gin"

	"ecommerce/internal/models"
	"ecommerce/internal/utils"
)

func (s *Server) authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			utils.UnauthorizedResponse(c, "Unauthorized", nil)
			c.Abort()
			return
		}
		token := strings.Split(authHeader, " ")
		if len(token) != 2 || token[0] != "Bearer" {
			utils.UnauthorizedResponse(c, "Unauthorized", nil)
			c.Abort()
			return
		}
		claims, err := utils.ValidateToken(token[1], s.config.JWT.Secret)
		if err != nil {
			utils.UnauthorizedResponse(c, "Unauthorized", err)
			c.Abort()
			return
		}
		c.Set("user_id", claims.UserID)
		c.Set("user_email", claims.Email)
		c.Set("user_role", claims.Role)
		c.Next()
	}
}

func (s *Server) adminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, ok := c.Get("user_role")
		if !ok {
			utils.ForbiddenResponse(c, "Forbidden", nil)
			c.Abort()
			return
		}
		userRole, roleOK := role.(string)
		if !roleOK {
			utils.ForbiddenResponse(c, "Forbidden", nil)
			c.Abort()
			return
		}
		if userRole != string(models.UserRoleAdmin) {
			utils.ForbiddenResponse(c, "Forbidden", nil)
			c.Abort()
			return
		}
		c.Next()
	}
}
