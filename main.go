package main

import (
	"log"
	"os"
	"project-antrian/config"
	"project-antrian/routes"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/joho/godotenv"
)

func main() {
	// 1. Load Environment Variables
	// Diubah menjadi log.Println agar aplikasi tidak berhenti (crash) saat di Railway.
	// Di server produksi seperti Railway, file .env memang biasanya tidak ada karena
	// kita menggunakan Variables di Dashboard.
	err := godotenv.Load()
	if err != nil {
		log.Println("Note: .env file tidak ditemukan, menggunakan variabel sistem server.")
	}

	// 2. Koneksi Database
	// PENTING: Pastikan di dalam fungsi ConnectDB() kamu memanggil AutoMigrate
	// agar tabel muncul di Railway.
	config.ConnectDB()

	// 3. Inisialisasi Fiber
	app := fiber.New()

	// 4. Middleware CORS (Penting agar Next.js di Vercel bisa akses)
	app.Use(cors.New(cors.Config{
		// Tambahkan domain Vercel kamu di sini (pisahkan dengan koma).
		// Ini untuk mencegah error CORS yang sempat kamu alami sebelumnya.
		AllowOrigins:     "http://localhost:3000, http://127.0.0.1:3000, https://sistem-manajemen-antrian.vercel.app",
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
		AllowMethods:     "GET, POST, PUT, DELETE, OPTIONS",
		ExposeHeaders:    "Content-Disposition",
		AllowCredentials: true,
	}))

	// 5. Test Route
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("API Sistem Antrian Berjalan!")
	})

	// Setup Routes
	routes.SetupRoutes(app)

	// 6. Jalankan Server
	// Railway akan memberikan port secara otomatis melalui variabel PORT.
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Fatal(app.Listen(":" + port))
}
