package middleware

import "github.com/gofiber/fiber/v2"

type Locals struct {
	UserId     string
	Role       string
	IsVerified bool
}

func (l *Locals) GetLocals(c *fiber.Ctx) Locals {
	userId, ok := c.Locals("user_id").(string)
	if ok {
		l.UserId = userId
	}

	role, ok := c.Locals("role").(string)
	if ok {
		l.Role = role
	}

	isVerified, ok := c.Locals("is_verified").(bool)
	if ok {
		l.IsVerified = isVerified
	}

	return *l
}

func (l *Locals) GetUserId() string {
	return l.UserId
}

func (l *Locals) GetRole() string {
	return l.Role
}

func (l *Locals) GetIsVerified() bool {
	return l.IsVerified
}
