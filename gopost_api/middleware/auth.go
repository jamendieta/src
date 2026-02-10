package middleware

import (
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jamendieta/gopost-api/config"
	"github.com/jamendieta/gopost-api/handlers"
	"github.com/jamendieta/gopost-api/server"
)

func AuthMiddleware(next server.HandleFunc) server.HandleFunc {
	return func(c *server.Context) {
		authHeader := c.Request.Header.Get("Authorization")
		if authHeader == "" {
			handlers.RespondError(c, handlers.NewAppError(http.StatusUnauthorized, "Authorization header missing"))
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			handlers.RespondError(c, handlers.NewAppError(http.StatusUnauthorized, "Invalid Authorization header format"))
			return
		}

		tokenString := parts[1]
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, handlers.NewAppError(http.StatusUnauthorized, "Unexpected signing method")
			}
			return []byte(config.AppConfig.JWTSecret), nil
		})

		if err != nil || !token.Valid {
			handlers.RespondError(c, handlers.NewAppError(http.StatusUnauthorized, "Invalid token"))
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			handlers.RespondError(c, handlers.NewAppError(http.StatusUnauthorized, "Invalid token claims"))
			return
		}
		userId, ok := claims["user_id"].(float64)
		if !ok {
			handlers.RespondError(c, handlers.NewAppError(http.StatusUnauthorized, "Invalid user ID in token claims"))
			return
		}

		c.SetUserID(uint(userId))
		next(c)
	}
}
