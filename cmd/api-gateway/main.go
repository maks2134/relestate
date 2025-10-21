package main

import (
	"log"
	"os"
	"time"

	"bytes"
	"github.com/gofiber/fiber/v2"
	"io"
	"net/http"
)

func main() {
	authAddr := os.Getenv("AUTH_HTTP_ADDR")
	if authAddr == "" {
		authAddr = "http://auth-service:8081"
	}

	app := fiber.New()

	app.Post("/api/register", func(c *fiber.Ctx) error {
		resp, err := http.Post(authAddr+"/register", "application/json", bytes.NewReader(c.Body()))
		if err != nil {
			return c.Status(502).JSON(fiber.Map{"error": "bad gateway"})
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return c.Status(resp.StatusCode).Send(b)
	})

	app.Post("/api/login", func(c *fiber.Ctx) error {
		resp, err := http.Post(authAddr+"/login", "application/json", bytes.NewReader(c.Body()))
		if err != nil {
			return c.Status(502).JSON(fiber.Map{"error": "bad gateway"})
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return c.Status(resp.StatusCode).Send(b)
	})

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "gateway ok", "time": time.Now()})
	})

	log.Fatal(app.Listen(":8080"))
}
