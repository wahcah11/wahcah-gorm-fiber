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