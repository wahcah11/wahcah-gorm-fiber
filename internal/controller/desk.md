# Controler adalah pelayan. dia tidak boleh memasak (service) bahkan mengambil bahan mentah (Repository)
# Controler hanya menerima pesanan dari *fiber.Ctx
# Controler hanya menerima hasil masakan (service)
# Controler menyajikan ke pelayan (Merubah ke Json)

# Flow atau elemen yang harus ada :
1. type UserController struct : Mengambil data dari service (koki)
2. func NewUserController(userService service.UserService) *UserController : Menugaskan pelayan baru dengan kelengkapan tugas dan stuct. Istilahkan object lah dalam oop
3. func (h *UserController) CreateUser(c *fiber.Ctx) error  : handler Tugas Spesifik yang dimiliki pelayan.


# Terhubung dengan :
1. Main.go -> manajer merekrut pelayan
2. router.go -> mengatur jalur http dan wajib dipanggil oleh router.go



# Flow yang sudah ada dalam project :
1. user_controller.go -> main.go, router.go




# Basic Template :
```go
package controller

import "github.com/gofiber/fiber/v2"

// Definisikan struct controller (kosong untuk saat ini)
type HelloController struct {
	// Di masa depan, service Anda akan ditaruh di sini
}

// "Constructor" untuk membuat controller baru
func NewHelloController() *HelloController {
	return &HelloController{}
}

// Method handler untuk GET /api/hello
func (h *HelloController) GetHello(c *fiber.Ctx) error {
	// Kembalikan JSON sederhana
	return c.JSON(fiber.Map{
		"status":  "success",
		"message": "Hello, World!",
	})
}
```