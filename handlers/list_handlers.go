package handlers

import "github.com/gofiber/fiber/v3"

func GetFullList(c fiber.Ctx) error {
	return c.SendString("Hello, World!")
}

func GetDynamicResponse(c fiber.Ctx) error {
	name := c.Params("name")

	return c.SendString("Hello, " + name)
}

func Registeration(c fiber.Ctx) error {
	return c.SendString("i am a Post request")
}
