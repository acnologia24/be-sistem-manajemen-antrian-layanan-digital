package config

import (
	"log"
	"os"

	"project-antrian/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	// Membaca variabel baru dari .env
	dsn := os.Getenv("SUPABASE_DSN")

	// Membuka koneksi menggunakan DSN tunggal
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Gagal terhubung ke database Supabase!", err)
	}

	// Melakukan migrasi tabel secara otomatis
	db.AutoMigrate(&models.User{}, &models.Service{})

	DB = db
	log.Println("Koneksi Supabase Berhasil!")
}
