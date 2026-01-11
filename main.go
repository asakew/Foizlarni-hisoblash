package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/template/html/v2"
)

func main() {
	// Create a new engine
	engine := html.New("./", ".html")

	// Create a new Fiber instance with custom configuration
	app := fiber.New(fiber.Config{
		AppName:       "Foizlarni hisoblash",
		Views:         engine,
		Prefork:       true, // Enable prefork for better performance + multicore utilization
		CaseSensitive: true, // Enable case-sensitive routing + distinguish /Route and /route
		StrictRouting: true, // Enable strict routing + distinguish /route and /route/
	})

	// Serve static from the "public" directory
	app.Static("/static", "./public")

	app.Use(recover.New()) // Recover from panics
	app.Use(logger.New())  // Log requests

	// Define a simple route
	app.Get("/", func(c *fiber.Ctx) error {
		// Render index
		return c.Render("index", fiber.Map{
			"pageTitle": "Foizlarni hisoblash",
			"Title":     "Foiz Kalkulyatori",
		})
	})

	log.Fatal(app.Listen(":3000"))
}
