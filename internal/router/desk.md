# Route adalah buku menu
# Controler atau pelayan memberikan buku menu ke user (Itu hubungan Route dan Controller)

# Flow atau Elemen yang harus ada :
1. func SetupRoutes(app *fiber.App, hello *controller.HelloController) : fungsi utama yang dipanggil main.go membawa parameter app dan controller
2. api := app.Group("/api") -> untuk membuat versioning atau grup. Middleware nanti juga digunakan pada bagian ini.
3. api.Get("/hello", hello.GetHello) -> method spesifik dan handler yang dipanggil

# Terhubung dengan :
1. main.go -> dipanggil disana
2. Controller -> memanggil kontroler melalui parameter


# Flow yang sudah ada dalam project :
1. router.go -> main.go, hello_controller.go


# Basic Template :
``` go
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
```