package main

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"gogag/config"
	"gogag/data"
	"gogag/middleware"
	"gogag/router"
	"log"
	"strings"
)

func main() {
	// Start WebSocket listener in the background
	data.StartWebSocketListener()

	app := fiber.New()
	app.Use(logger.New())
	app.Use(cors.New())
	app.Use(middleware.RateLimiter())
	router.SetupRoutes(app)

	app.Use(cors.New(cors.Config{
		AllowOrigins:     strings.Join(config.GetAllowedOrigins(), ","),
		AllowCredentials: true,
		AllowMethods:     "GET,POST,HEAD,PUT,DELETE,PATCH,OPTIONS",
	}))

	app.Use(func(c *fiber.Ctx) error {
		return c.SendStatus(404)
	})

	port := config.Config("PORT")

	err := app.Listen(":" + port)
	if err != nil {
		log.Fatalf("Error starting the server: %v", err)
	}
}
