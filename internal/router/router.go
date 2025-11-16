package router

import (
	"project_wahcah/internal/controller" // Sesuaikan "project_wahcah" dengan nama modul Anda

	"github.com/gofiber/fiber/v2"
)

// Fungsi ini akan dipanggil oleh main.go
func SetupRoutes(app *fiber.App, hello *controller.HelloController) {

	// Buat grup /api
	api := app.Group("/api")

	// Petakan GET /api/hello ke method HelloController.GetHello
	api.Get("/hello", hello.GetHello)
}