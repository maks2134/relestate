package auth

import (
	"time"

	"github.com/gofiber/fiber/v2"
)

func RunHTTPServer(svc *Service) error {
	app := fiber.New()

	app.Post("/register", func(c *fiber.Ctx) error {
		var body struct {
			Email    string `json:"email"`
			Password string `json:"password"`
			Name     string `json:"name"`
		}
		if err := c.BodyParser(&body); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "bad request"})
		}
		user, tokens, err := svc.Register(c.Context(), body.Email, body.Password, body.Name)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{
			"user":  user,
			"token": tokens,
		})
	})

	app.Post("/login", func(c *fiber.Ctx) error {
		var body struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if err := c.BodyParser(&body); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "bad request"})
		}
		user, tokens, err := svc.Login(c.Context(), body.Email, body.Password)
		if err != nil {
			return c.Status(401).JSON(fiber.Map{"error": err.Error()})
		}
		c.Cookie(&fiber.Cookie{
			Name:     "access_token",
			Value:    tokens.AccessToken,
			Expires:  tokens.ExpiresAt,
			HTTPOnly: true,
			Secure:   false,
		})
		return c.JSON(fiber.Map{"user": user, "tokens": tokens})
	})

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "time": time.Now()})
	})

	return app.Listen(":8081")
}
