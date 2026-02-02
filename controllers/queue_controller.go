package controllers

import (
	"bytes"
	"fmt"
	"project-antrian/config"
	"project-antrian/models"
	"project-antrian/utils"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jung-kurt/gofpdf"
)

// CreateQueue - User mengambil nomor antrian
func CreateQueue(c *fiber.Ctx) error {
	// 1. Ambil Service ID dari body
	var body struct {
		ServiceID string `json:"service_id"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Service ID diperlukan"})
	}

	// 2. Ambil User ID dari middleware JWT
	userIDStr := c.Locals("user_id").(string)
	userID, _ := uuid.Parse(userIDStr)
	serviceID, _ := uuid.Parse(body.ServiceID)

	// 3. Cari info layanan (untuk ambil kodenya, misal 'A')
	var service models.Service
	if err := config.DB.First(&service, "id = ?", serviceID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"message": "Layanan tidak ditemukan"})
	}

	// 4. Hitung jumlah antrian hari ini untuk layanan tersebut
	var count int64
	today := time.Now().Format("2006-01-02")
	config.DB.Model(&models.Queue{}).
		Where("service_id = ? AND DATE(created_at) = ?", serviceID, today).
		Count(&count)

	nextNumber := int(count) + 1
	displayNum := fmt.Sprintf("%s-%03d", service.Code, nextNumber) // Hasil: A-001

	// 5. Simpan ke Database
	queue := models.Queue{
		UserID:      &userID,
		ServiceID:   serviceID,
		QueueNumber: nextNumber,
		DisplayNum:  displayNum,
		Status:      "waiting",
	}

	if err := config.DB.Create(&queue).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Gagal mengambil antrian"})
	}

	return utils.JSONResponse(c, 201, true, "Berhasil mengambil antrian", queue)
}

// GetDashboardStatus - Melihat status antrian secara umum
func GetDashboardStatus(c *fiber.Ctx) error {
	// Inisialisasi dengan make agar hasilnya [] bukan null
	results := make([]map[string]interface{}, 0)

	// Logika range waktu untuk menghindari SLOW SQL DATE()
	now := time.Now()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	endOfDay := startOfDay.AddDate(0, 0, 1)

	// Query
	err := config.DB.Table("queues").
		Select("services.name, queues.display_num as current_queue, queues.status").
		Joins("join services on services.id = queues.service_id").
		Where("queues.status = ? AND queues.created_at >= ? AND queues.created_at < ?",
			"processing", startOfDay, endOfDay).
		Scan(&results).Error

	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Gagal mengambil data dashboard"})
	}

	return c.JSON(results)
}

// CallNextQueue - Admin memanggil antrian berikutnya
func CallNextQueue(c *fiber.Ctx) error {
	var body struct {
		ServiceID string `json:"service_id"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Service ID diperlukan"})
	}

	serviceID, _ := uuid.Parse(body.ServiceID)
	today := time.Now().Format("2006-01-02")

	// 1. (Opsional) Ubah antrian yang sebelumnya 'processing' di layanan ini menjadi 'completed'
	config.DB.Model(&models.Queue{}).
		Where("service_id = ? AND status = ? AND DATE(created_at) = ?", serviceID, "processing", today).
		Update("status", "completed")

	// 2. Cari antrian berikutnya yang sedang 'waiting' (Urutkan berdasarkan waktu terkecil/tertua)
	var nextQueue models.Queue
	err := config.DB.Where("service_id = ? AND status = ? AND DATE(created_at) = ?", serviceID, "waiting", today).
		Order("created_at asc").
		First(&nextQueue).Error

	if err != nil {
		return c.Status(404).JSON(fiber.Map{"message": "Tidak ada antrian menunggu untuk layanan ini"})
	}

	// 3. Update status menjadi 'processing' dan set waktu panggil
	now := time.Now()
	nextQueue.Status = "processing"
	nextQueue.CalledAt = &now

	config.DB.Save(&nextQueue)

	return c.JSON(fiber.Map{
		"message": "Memanggil antrian " + nextQueue.DisplayNum,
		"data":    nextQueue,
	})
}

// CompleteQueue - Menandai antrian selesai secara manual
func CompleteQueue(c *fiber.Ctx) error {
	id := c.Params("id")
	config.DB.Model(&models.Queue{}).Where("id = ?", id).Update("status", "completed")
	return c.JSON(fiber.Map{"message": "Antrian selesai"})
}

// GetQueueStats - Mendapatkan statistik antrian hari ini
func GetQueueStats(c *fiber.Ctx) error {
	today := time.Now().Format("2006-01-02")

	type Stats struct {
		Total      int64 `json:"total"`
		Waiting    int64 `json:"waiting"`
		Processing int64 `json:"processing"`
		Completed  int64 `json:"completed"`
	}

	var stats Stats

	// Hitung total antrian hari ini
	config.DB.Model(&models.Queue{}).Where("DATE(created_at) = ?", today).Count(&stats.Total)

	// Hitung berdasarkan status
	config.DB.Model(&models.Queue{}).Where("DATE(created_at) = ? AND status = ?", today, "waiting").Count(&stats.Waiting)
	config.DB.Model(&models.Queue{}).Where("DATE(created_at) = ? AND status = ?", today, "processing").Count(&stats.Processing)
	config.DB.Model(&models.Queue{}).Where("DATE(created_at) = ? AND status = ?", today, "completed").Count(&stats.Completed)

	// Statistik per Layanan (Group By)
	type ServiceStats struct {
		ServiceName string `json:"service_name"`
		Total       int64  `json:"total"`
	}
	var serviceStats []ServiceStats
	config.DB.Table("queues").
		Select("services.name as service_name, count(queues.id) as total").
		Joins("join services on services.id = queues.service_id").
		Where("DATE(queues.created_at) = ?", today).
		Group("services.name").
		Scan(&serviceStats)

	return c.JSON(fiber.Map{
		"summary": stats,
		"details": serviceStats,
	})
}

func DownloadTicket(c *fiber.Ctx) error {
	fmt.Println(">>> Request Download Masuk ke Controller!")
	id := c.Params("id")
	var queue models.Queue

	// 1. Ambil data antrian lengkap dengan informasi layanannya
	// Gunakan UUID parse untuk memastikan ID valid
	err := config.DB.Preload("Service").First(&queue, "id = ?", id).Error
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"message": "Data antrian tidak ditemukan"})
	}

	// 2. Generate PDF ke dalam Buffer
	pdf := gofpdf.New("P", "mm", "A6", "") // Ukuran A6 cocok untuk tiket
	pdf.AddPage()

	// --- Konfigurasi Warna ---
	blueHeader := []int{37, 99, 235} // Biru (Blue-600 di Tailwind)
	grayText := []int{107, 114, 128} // Abu-abu (Gray-500)

	// --- Label Kode Layanan (Badge Style) ---
	pdf.SetTextColor(blueHeader[0], blueHeader[1], blueHeader[2])
	pdf.SetFont("Arial", "B", 10)
	pdf.CellFormat(0, 5, fmt.Sprintf("KODE: %s", queue.Service.Code), "", 1, "C", false, 0, "")

	// --- Nomor Antrian Besar ---
	pdf.SetTextColor(blueHeader[0], blueHeader[1], blueHeader[2])
	pdf.SetFont("Arial", "B", 50)
	pdf.CellFormat(0, 35, queue.DisplayNum, "", 1, "C", false, 0, "")

	// --- Nama Layanan ---
	pdf.SetFont("Arial", "B", 14)
	pdf.CellFormat(0, 10, queue.Service.Name, "", 1, "C", false, 0, "")
	pdf.Ln(2)

	// --- Deskripsi/Garis Pemisah ---
	pdf.SetDrawColor(229, 231, 235) // Light Gray
	pdf.Line(20, pdf.GetY()+5, 85, pdf.GetY()+5)
	pdf.Ln(10)

	// --- Footer & Waktu ---
	pdf.SetTextColor(grayText[0], grayText[1], grayText[2])
	pdf.SetFont("Arial", "", 9)
	pdf.CellFormat(0, 5, "Harap simpan tiket ini,", "", 1, "C", false, 0, "")
	pdf.CellFormat(0, 5, "tunggu nomor Anda dipanggil.", "", 1, "C", false, 0, "")

	pdf.Ln(5)
	pdf.SetFont("Arial", "I", 8)
	pdf.CellFormat(0, 5, "Waktu: "+queue.CreatedAt.Format("02 Jan 2006 15:04:05"), "", 1, "C", false, 0, "")

	// --- Footer QR Code Placeholder (Opsional) ---
	// pdf.Rect(42, pdf.GetY()+5, 20, 20, "D") // Garis kotak untuk simulasi QR

	// Simpan ke buffer
	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Gagal generate PDF"})
	}

	// 3. Set Header dan Kirim Response
	c.Set("Content-Type", "application/pdf")
	// Nama file dinamis agar user tidak bingung
	fileName := fmt.Sprintf("attachment; filename=tiket-%s.pdf", queue.DisplayNum)
	c.Set("Content-Disposition", fileName)

	// Kirim isi buffer ke client
	return c.Send(buf.Bytes())
}

// CallQueue digunakan oleh Admin untuk memanggil nomor antrian
func CallQueue(c *fiber.Ctx) error {
	id := c.Params("id")
	db := config.DB

	var queue models.Queue
	if err := db.First(&queue, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"message": "Antrian tidak ditemukan"})
	}

	// Update status menjadi 'called'
	// Ini akan memicu Supabase Realtime di frontend user!
	queue.Status = "called"
	db.Save(&queue)

	return c.JSON(fiber.Map{
		"message": "Nomor " + queue.DisplayNum + " dipanggil!",
		"data":    queue,
	})
}
