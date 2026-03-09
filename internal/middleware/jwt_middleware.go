package middleware

import (
	"arena-sports/internal/utils"
	"os"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func Protected() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return utils.ReturnError(c, fiber.StatusUnauthorized, "Missing Authorization Header")
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			return utils.ReturnError(c, fiber.StatusUnauthorized, "Invalid Token Format")
		}

		tokenString := parts[1]
		secret := os.Getenv("JWT_SECRET")

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fiber.ErrUnauthorized
			}
			return []byte(secret), nil
		})

		if err != nil || !token.Valid {
			return utils.ReturnError(c, fiber.StatusUnauthorized, "Invalid or Expired Token")
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			return utils.ReturnError(c, fiber.StatusUnauthorized, "Invalid Token Claims")
		}

		c.Locals("user_id", claims["user_id"])
		c.Locals("role", claims["role"])

		return c.Next()
	}
}

func AdminOnly() fiber.Handler {
	return func(c *fiber.Ctx) error {
		role := c.Locals("role")
		if role != "admin" {
			return utils.ReturnError(c, fiber.StatusForbidden, "Admin access required")
		}
		return c.Next()
	}
}
