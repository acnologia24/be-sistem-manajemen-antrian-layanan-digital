package routes

import (
	"project-antrian/controllers"
	"project-antrian/middleware"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	api := app.Group("/api")

	api.Get("/queues/download/:id", controllers.DownloadTicket)

	// --- Public Auth ---
	auth := api.Group("/auth")
	auth.Post("/register", controllers.Register)
	auth.Post("/login", controllers.Login)

	// --- Protected (Perlu Login) ---
	api.Use(middleware.Authenticate)

	// Route untuk melihat daftar layanan (bisa diakses User & Admin)
	api.Get("/services", controllers.GetAllServices)
	api.Get("/services/:id", controllers.GetServiceByID)

	// --- Admin Only ---
	// CRUD Layanan yang mengubah data hanya untuk Admin
	adminService := api.Group("/services", middleware.AdminOnly)
	adminService.Post("/", controllers.CreateService)
	adminService.Put("/:id", controllers.UpdateService)
	adminService.Delete("/:id", controllers.DeleteService)

	// --- Antrian ---
	api.Post("/queues", controllers.CreateQueue)          // User ambil tiket
	api.Get("/dashboard", controllers.GetDashboardStatus) // Lihat status live

	// Admin Only - Manajemen Antrian
	adminQueue := api.Group("/queues", middleware.AdminOnly)
	adminQueue.Post("/call", controllers.CallNextQueue)        // Panggil nomor berikutnya
	adminQueue.Put("/complete/:id", controllers.CompleteQueue) // Selesaikan manual

	// Admin Only - Dashboard & Statistik
	adminStats := api.Group("/stats", middleware.AdminOnly)
	adminStats.Get("/today", controllers.GetQueueStats)
}
