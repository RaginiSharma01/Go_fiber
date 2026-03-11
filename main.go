package main

import (
	"fiber/handlers"
	"log"

	"github.com/gofiber/fiber/v3"
)

func main() {

	app := fiber.New()

	app.Get("/api/list", handlers.GetFullList)

	// dynamic routing
	app.Get("/:name", handlers.GetDynamicResponse)

	app.Post("/api/register", handlers.Registeration)

	app.Get("/user/:name/books/:title", func(c fiber.Ctx) error {
		name := c.Params("name")
		title := c.Params("title")

		return c.SendString(name + "\n" + title)
	})

	// Plus - greedy - not optional
	app.Get("/user/+", func(c fiber.Ctx) error {
		return c.SendString(c.Params("+"))
	})

	// Optional parameter
	app.Get("/user/:name?", func(c fiber.Ctx) error {
		return c.SendString(c.Params("name"))
	})

	// Wildcard - greedy - optional
	app.Get("/user/*", func(c fiber.Ctx) error {
		return c.SendString(c.Params("*"))
	})

	// Escaped parameter character
	app.Get(`/v1/some/resource/name\:customVerb`, func(c fiber.Ctx) error {
		return c.SendString("Hello, Community")
	})

	log.Fatal(app.Listen(":3000"))
}
