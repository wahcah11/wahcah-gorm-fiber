package main

import (
	"log"
	"os"
	"project_wahcah/internal/controller" // Sesuaikan nama modul
	"project_wahcah/internal/router"     // Sesuaikan nama modul

	"github.com/gofiber/fiber/v2"
)

func main() {
	// 1. Inisialisasi Fiber
	app := fiber.New()

	// 2. Inisialisasi Dependencies (Controller)
	// (Di sini kita belum perlu Database, Service, atau Repo)
	helloController := controller.NewHelloController()

	// 3. Setup Router
	// "Suntikkan" controller ke dalam router
	router.SetupRoutes(app, helloController)

	// 4. Ambil Port dari .env (podman-compose.yml)
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080" // Fallback
	}

	// 5. Jalankan Server
	log.Printf("Server starting on port :%s", port)
	log.Fatal(app.Listen(":" + port))
}