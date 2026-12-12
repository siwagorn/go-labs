package main

import (
	"rest-api/storage"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

type CreateTaskInput struct {
	Title string `json:"title" validate:"required,min=3"`
}

var validate = validator.New()

func main() {
	app := fiber.New()
	app.Use(logger.New())
	app.Use(recover.New())

	app.Post("/tasks", func(c *fiber.Ctx) error {
		var input CreateTaskInput

		// 1. แกะ JSON เข้า struct
		if err := c.BodyParser(&input); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		// 2. Validate struct (Fiber ไม่มี built-in validator เหมือน Gin)
		if err := validate.Struct(&input); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		task, err := storage.AppendTask(input.Title, "fiber")
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"message": "สร้างสำเร็จ",
			"task":    task,
		})
	})

	app.Listen(":8080")
}