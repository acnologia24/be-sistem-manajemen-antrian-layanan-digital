package controllers

import (
	"project-antrian/config"
	"project-antrian/models"
	"project-antrian/utils"

	"github.com/gofiber/fiber/v2"
)

// Get All Services
func GetAllServices(c *fiber.Ctx) error {
	var services []models.Service
	config.DB.Find(&services)
	return utils.JSONResponse(c, 200, true, "Daftar layanan berhasil diambil", services)
}

// Get Service By ID
func GetServiceByID(c *fiber.Ctx) error {
	id := c.Params("id")
	var service models.Service

	// Cari layanan berdasarkan ID
	if err := config.DB.First(&service, "id = ?", id).Error; err != nil {
		return utils.JSONResponse(c, 404, false, "Layanan tidak ditemukan", nil)
	}

	// Kembalikan response sukses
	return utils.JSONResponse(c, 200, true, "Detail layanan berhasil diambil", service)
}

// Create Service
func CreateService(c *fiber.Ctx) error {
	service := new(models.Service)

	if err := c.BodyParser(service); err != nil {
		return utils.JSONResponse(c, 400, false, "Format data salah", nil)
	}

	if service.Name == "" || service.Code == "" {
		return utils.JSONResponse(c, 400, false, "Nama dan Kode layanan wajib diisi", nil)
	}

	if err := config.DB.Create(&service).Error; err != nil {
		return utils.JSONResponse(c, 500, false, "Gagal membuat layanan, kode mungkin sudah ada", nil)
	}

	return utils.JSONResponse(c, 201, true, "Layanan berhasil dibuat", service)
}

// Update Service
func UpdateService(c *fiber.Ctx) error {
	id := c.Params("id")
	var service models.Service

	if err := config.DB.First(&service, "id = ?", id).Error; err != nil {
		return utils.JSONResponse(c, 404, false, "Layanan tidak ditemukan", nil)
	}

	if err := c.BodyParser(&service); err != nil {
		return utils.JSONResponse(c, 400, false, "Format data salah", nil)
	}

	config.DB.Save(&service)
	return utils.JSONResponse(c, 200, true, "Layanan berhasil diperbarui", service)
}

// Delete Service
func DeleteService(c *fiber.Ctx) error {
	id := c.Params("id")
	var service models.Service

	if err := config.DB.First(&service, "id = ?", id).Error; err != nil {
		return utils.JSONResponse(c, 404, false, "Layanan tidak ditemukan", nil)
	}

	// GORM akan melakukan Soft Delete jika model Service memiliki gorm.Model
	config.DB.Delete(&service)
	return utils.JSONResponse(c, 200, true, "Layanan berhasil dihapus", nil)
}
