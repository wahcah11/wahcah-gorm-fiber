# main adalah manajer restoran

# Flow atau elemen yang harus ada :
1. db := database.InitDatabase() : memasang kulkas
2. userRepo := repository.NewUserRepository(db) : rekrut asisten dapur
3. userService := service.NewUserService(userRepo) : merekrut koki
4. userController := controller.NewUserController(userService) : merekrut karyawan
5. router.SetupRoutes(app, helloController, userController) : menyiapkan buku menu


# Basic Template :
```go
package main

import (
	"log"
	"os"
	"project_wahcah/internal/controller"
	"project_wahcah/internal/database" // BARU
	"project_wahcah/internal/repository" // BARU
	"project_wahcah/internal/router"
	"project_wahcah/internal/service" // BARU

	"github.com/gofiber/fiber/v2"
)

func main() {
	// 1. PASANG KULKAS (Inisialisasi Database)
	db := database.InitDatabase()

	// 2. REKRUT KARYAWAN (Inisialisasi Rantai Dependency)
	// (Mulai dari paling belakang)
	
	// -> Rekrut Asisten Dapur (Repo)
	userRepo := repository.NewUserRepository(db)
	
	// -> Rekrut Koki (Service), berikan dia Asisten
	userService := service.NewUserService(userRepo)
	
	// -> Rekrut Pelayan (Controller), berikan dia Koki
	userController := controller.NewUserController(userService)

	// -> Rekrut Pelayan Hello (sederhana)
	helloController := controller.NewHelloController()

	// 3. INISIALISASI SERVER (Fiber)
	app := fiber.New()

	// 4. SUSUN BUKU MENU (Setup Router)
	// Berikan *semua* pelayan ke router
	router.SetupRoutes(app, helloController, userController)

	// 5. BUKA RESTORAN (Jalankan Server)
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}
	
	log.Printf("Server starting on port :%s", port)
	log.Fatal(app.Listen(":" + port))
}

```