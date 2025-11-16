# services adalah seorang koki yang memiliki asisten dapur (repository)
# Tentu koki harus bisa menerima bahan dan mengolah menjadi masakan


# Flow atau elemen yang harus ada :
1. type UserService interface : blue print koki dapat melakukan apasaja
2. type userServiceImpl struct : koki memiliki properti apa saja. salah satunya assisten dapur
3. func NewUserService(userRepo repository.UserRepository) UserService : perekrut atau definisi koki baru
4. func (s *userServiceImpl) CreateUser(req request.CreateUserRequest) (response.UserResponse, error) : implement dari interface


# Terhubung dengan :
1. controller -> koki memberikan ke pelayan
2. main -> direkrut oleh manajer



# Flow yang sudah ada dalam project :
1. user_service.go -> main.go, hello_controller.go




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