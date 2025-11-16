package model

import "gorm.io/gorm"

// User merepresentasikan tabel 'users' di database
type User struct {
	gorm.Model // Otomatis menambah ID, CreatedAt, UpdatedAt, DeletedAt
	Name     string
	Email    string `gorm:"unique"` // Email harus unik
	Password string // Ini akan kita simpan sebagai hash
}