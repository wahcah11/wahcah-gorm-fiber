# database adalah kulkas
# main akan memasang kulkas

# Flow atau elemen yang harus ada :
1. func InitDatabase() *gorm.DB : inisialisasi database yang terhubung dengan model

# Terhubung dengan :
1. Main.go -> manajer membeli kulkas dan memasangnya



# Flow yang sudah ada dalam project :
1. user_controller.go -> main.go, router.go




# Basic Template :
```go
package database

import (
	"fmt"
	"log"
	"os"
	"project_wahcah/internal/model" // Kita perlu ini untuk Migrasi

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func InitDatabase() *gorm.DB {
	// Ambil info koneksi dari Env (podman-compose.yml)
	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASS")
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	name := os.Getenv("DB_NAME")

	// "Data Source Name" (DSN)
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		user, pass, host, port, name,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Gagal terhubung ke database: %v", err)
	}

	log.Println("Koneksi database berhasil.")

	// OTOMATIS MIGRASI: Buat tabel "users" jika belum ada
	db.AutoMigrate(&model.User{})
	log.Println("Migrasi database berhasil.")

	return db
}
```