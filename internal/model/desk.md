# Model Adalah bahan mentah yang ada pada kulkas (database)

# Flow atau elemen yang harus ada :
1. Struct : Mendefinisikan struktur database dengan bentuk oop


# Terhubung dengan :
1. Repository : untuk membentuk database dengan library seperti gorm.
2. service : database hanya boleh diakses oleh services



# Flow yang sudah ada dalam project :
1. user_model -> user_repository.go, user_service.go, database.go




# Basic Template :
```go
package model

import "gorm.io/gorm"

// User merepresentasikan tabel 'users' di database
type User struct {
	gorm.Model // Otomatis menambah ID, CreatedAt, UpdatedAt, DeletedAt
	Name     string
	Email    string `gorm:"unique"` // Email harus unik
	Password string // Ini akan kita simpan sebagai hash
}
```