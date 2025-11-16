package config

import (
	"log"
	"os"
	"github.com/joho/godotenv" // Library bagus untuk membaca file .env
)

// Config adalah struct yang menampung SEMUA variabel dari Papan Pengumuman
type Config struct {
	AppPort  string
	DBHost   string
	DBPort   string
	DBUser   string
	DBPass   string
	DBName   string
	JWTSecret string // (Untuk nanti)
}

// Global variable untuk menyimpan config yang sudah dibaca
var AppConfig *Config

// LoadConfig adalah fungsi yang membaca "Papan Pengumuman"
// Ini hanya dijalankan SATU KALI di main.go
func LoadConfig() {
	// (Opsional) Coba baca dari file .env dulu,
	// ini berguna jika tidak pakai Podman
	err := godotenv.Load()
	if err != nil {
		log.Println("Tidak menemukan file .env, membaca dari Environment System...")
	}

	// Baca satu per satu
	AppConfig = &Config{
		AppPort:  os.Getenv("APP_PORT"),
		DBHost:   os.Getenv("DB_HOST"),
		DBPort:   os.Getenv("DB_PORT"),
		DBUser:   os.Getenv("DB_USER"),
		DBPass:   os.Getenv("DB_PASS"),
		DBName:   os.Getenv("DB_NAME"),
	}

	// (Beri nilai default jika kosong)
	if AppConfig.AppPort == "" {
		AppConfig.AppPort = "8080"
	}
}