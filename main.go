package main

import "github.com/gofiber/fiber/v3"

func main() {
	app := fiber.New()

	app.Get("/", func(c fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})

	//	dynamic routing
	app.Get("/:name", func(c fiber.Ctx) error {
		name := c.Params("name")

		return c.SendString("Hello, " + name)
	})
	app.Listen(":3000")
}
