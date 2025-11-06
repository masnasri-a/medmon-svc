package middleware

import (
	"github.com/gofiber/fiber/v3"
	"github.com/nasriadzlani/medmon-be-svc/internal/user"
)

func RoleMiddleware(allowedRoles ...user.Role) fiber.Handler {
	return func(c fiber.Ctx) error {
		role := c.Locals("role").(string)

		for _, allowedRole := range allowedRoles {
			if role == string(allowedRole) {
				return c.Next()
			}
		}

		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "Insufficient permissions",
		})
	}
}
