// Package auth มี middleware สำหรับตรวจ JWT และสิทธิ์ (role) ของผู้เรียก API
package auth

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
)

// role id ตามตาราง master_role
const (
	RoleEmployee   uint = 1
	RoleTeamLeader uint = 2
	RoleManager    uint = 3
)

const (
	localsUserID = "auth_user_id"
	localsRoleID = "auth_role_id"
	localsEmail  = "auth_email"
)

type claims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	RoleID uint   `json:"role_id"`
	jwt.RegisteredClaims
}

func RequireAuth(secret string) fiber.Handler {
	key := []byte(secret)

	return func(c fiber.Ctx) error {
		header := c.Get(fiber.HeaderAuthorization)
		tokenStr, ok := strings.CutPrefix(header, "Bearer ")
		if !ok || strings.TrimSpace(tokenStr) == "" {
			return unauthorized(c, "Missing token")
		}

		var cl claims
		_, err := jwt.ParseWithClaims(strings.TrimSpace(tokenStr), &cl,
			func(t *jwt.Token) (any, error) { return key, nil },
			jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), // กันการปลอม alg
			jwt.WithExpirationRequired(),
		)
		if err != nil {
			return unauthorized(c, "Invalid or expired token")
		}

		userID, err := strconv.ParseUint(cl.UserID, 10, 64)
		if err != nil || userID == 0 {
			return unauthorized(c, "Invalid token")
		}

		c.Locals(localsUserID, uint(userID))
		c.Locals(localsRoleID, cl.RoleID)
		c.Locals(localsEmail, cl.Email)
		return c.Next()
	}
}

func RequireRoles(roles ...uint) fiber.Handler {
	return func(c fiber.Ctx) error {
		roleID, ok := c.Locals(localsRoleID).(uint)
		if !ok {
			return unauthorized(c, "Missing token")
		}
		for _, r := range roles {
			if roleID == r {
				return c.Next()
			}
		}
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "You do not have permission to perform this action",
		})
	}
}

func CurrentUserID(c fiber.Ctx) uint {
	id, _ := c.Locals(localsUserID).(uint)
	return id
}

func CurrentRoleID(c fiber.Ctx) uint {
	id, _ := c.Locals(localsRoleID).(uint)
	return id
}

func unauthorized(c fiber.Ctx, msg string) error {
	return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": msg})
}
