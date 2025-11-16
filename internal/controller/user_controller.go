package controller

import (
	"project_wahcah/internal/dto/request"
	"project_wahcah/internal/service"

	"github.com/gofiber/fiber/v2"
)

// UserController (Struct / Sabuk Perlengkapan)
type UserController struct {
	userService service.UserService // Dia punya "Walkie-Talkie" ke Koki
}

// NewUserController (Perekrut Pelayan / Constructor)
func NewUserController(userService service.UserService) *UserController {
	return &UserController{userService: userService}
}

// CreateUser (Tugas / Method Handler)
func (h *UserController) CreateUser(c *fiber.Ctx) error {
	// 1. Ambil "Resep" (DTO) dari body request
	req := new(request.CreateUserRequest)
	if err := c.BodyParser(req); err != nil {
		// (Nanti ini harus kirim response error yang bagus)
		return err
	}
	
	// (Validasi DTO harusnya di sini)

	// 2. Teruskan "Resep" ke Koki (Service)
	userResponse, err := h.userService.CreateUser(*req)
	if err != nil {
		// (Nanti ini harus kirim response error yang bagus)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	// 3. Antar "Masakan" (Response DTO) ke Pelanggan
	return c.Status(fiber.StatusCreated).JSON(userResponse)
}