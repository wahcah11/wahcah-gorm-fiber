package router

import (
	"project_wahcah/internal/controller"
	"github.com/gofiber/fiber/v2"
)

// Terima *kedua* controller
func SetupRoutes(app *fiber.App,
	hello *controller.HelloController,
	user *controller.UserController, // Tambahkan ini
) {
	api := app.Group("/api")

	// Rute dari Hello
	api.Get("/hello", hello.GetHello)

	// Rute baru dari User
	api.Post("/users", user.CreateUser) // Tambahkan ini
}