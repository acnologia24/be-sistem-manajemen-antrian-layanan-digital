package middleware

import (
	"os"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func Authenticate(c *fiber.Ctx) error {
	// 1. TAMBAHKAN INI: Loloskan request OPTIONS (Preflight)
	// Browser mengirim OPTIONS tanpa header Authorization. Jika ditolak, request GET/POST tidak akan pernah jalan.
	if c.Method() == "OPTIONS" {
		return c.Next()
	}

	// 2. Ambil header Authorization
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"message": "Token tidak ditemukan"})
	}

	// 3. Format: Bearer <token>
	tokenString := strings.TrimPrefix(authHeader, "Bearer ")

	// 4. Parsing & Validasi Token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(os.Getenv("JWT_SECRET")), nil
	})

	if err != nil || !token.Valid {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"message": "Token tidak valid atau kedaluwarsa"})
	}

	// 5. Simpan Claims ke Locals agar bisa dipakai di Controller
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"message": "Gagal memproses klaim token"})
	}

	c.Locals("user_id", claims["user_id"])
	c.Locals("role", claims["role"])

	return c.Next()
}

// AdminOnly tetap sama
func AdminOnly(c *fiber.Ctx) error {
	role, ok := c.Locals("role").(string)
	if !ok || role != "admin" {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"message": "Akses ditolak: Anda bukan Admin",
		})
	}
	return c.Next()
}
