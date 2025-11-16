package database

import (
	"fmt"
	"log"

	"project_wahcah/config" // Mengimpor struct Config
	"project_wahcah/internal/model"  // Mengimpor Model untuk AutoMigrate

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// InitDatabase sekarang menerima struct Config yang sudah diisi
func InitDatabase(cfg *config.Config) *gorm.DB {

	// Ambil semua info koneksi dari parameter 'cfg'
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser,
		cfg.DBPass,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
	)

	// Buka koneksi GORM
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		// Hentikan aplikasi jika database gagal konek
		log.Fatalf("Gagal terhubung ke database: %v", err)
	}

	log.Println("Koneksi database berhasil.")

	// AutoMigrate: Hanya membuat tabel jika belum ada
	// Data Anda TIDAK akan tertimpa
	db.AutoMigrate(
		&model.User{}, // Cek rak 'users'
		// &model.Product{}, // (Contoh: tambahkan model baru di sini nanti)
	)
	log.Println("Migrasi database berhasil.")

	return db
}