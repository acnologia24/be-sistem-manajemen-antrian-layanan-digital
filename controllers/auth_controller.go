package controllers

import (
	"project-antrian/config"
	"project-antrian/models"
	"project-antrian/utils"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
)

func Register(c *fiber.Ctx) error {
	var data map[string]string
	if err := c.BodyParser(&data); err != nil {
		return err
	}

	// Hash Password
	password, _ := bcrypt.GenerateFromPassword([]byte(data["password"]), 14)

	role := data["role"]
	if role == "" {
		role = "user"
	}

	user := models.User{
		Username: data["username"],
		Email:    data["email"],
		Password: string(password),
		Role:     role, // Mengambil dari variabel role
	}

	if err := config.DB.Create(&user).Error; err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Gagal membuat user, email/username mungkin sudah ada"})
	}

	return c.JSON(fiber.Map{
		"message": "Registrasi berhasil!",
		"user":    user,
	})
}

func Login(c *fiber.Ctx) error {
	var data map[string]string
	if err := c.BodyParser(&data); err != nil {
		return err
	}

	var user models.User
	config.DB.Where("email = ?", data["email"]).First(&user)

	// Validasi User & Password
	if user.ID.String() == "00000000-0000-0000-0000-000000000000" {
		return c.Status(404).JSON(fiber.Map{"message": "User tidak ditemukan"})
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(data["password"])); err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Password salah"})
	}

	// Generate JWT
	token, err := utils.GenerateToken(user.ID, user.Role)
	if err != nil {
		return c.SendStatus(fiber.StatusInternalServerError)
	}

	return c.JSON(fiber.Map{
		"message": "Login berhasil",
		"token":   token,
		"role":    user.Role,
	})
}
