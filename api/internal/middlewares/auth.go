package middlewares

import (
	"net/http"
	"strings"

	"github.com/Isaacmaterr/crm-golang/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type AuthMiddleware struct {
	Config *config.Config
}

func NewAuthMiddleware(Config *config.Config) *AuthMiddleware {
	return &AuthMiddleware{
		Config: Config,
	}
}

func (authMiddleware *AuthMiddleware) AuthMiddlewareLogin() gin.HandlerFunc {

	return func(c *gin.Context) {
		authorization := c.GetHeader("Authorization")
		token := strings.TrimSpace(strings.Replace(authorization, "Bearer", "", 1))
		tokenValid, err := jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
			return []byte(authMiddleware.Config.JwtSecret), nil
		})
		if err != nil {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "token invalido",
			})
			c.Abort()
			return
		}

		if !tokenValid.Valid {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "token invalido a",
			})
			c.Abort()
			return
		}
		c.Set("user_id", tokenValid.Claims.(jwt.MapClaims)["id"])

		c.Next()
	}
}
