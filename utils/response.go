package utils

import "github.com/gofiber/fiber/v2"

// Response adalah struktur standar untuk semua API kita
type Response struct {
	Status  int         `json:"status"`
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

// JSONResponse adalah helper untuk mengirim response secara konsisten
func JSONResponse(c *fiber.Ctx, status int, success bool, message string, data interface{}) error {
	return c.Status(status).JSON(Response{
		Status:  status,
		Success: success,
		Message: message,
		Data:    data,
	})
}
