# Repository adalah asisten dapur
# bertugas berkomunikasi dengan dabase atau kulkas

# Flow atau elemen yang harus ada :
1. type UserRepository interface : mendefinisikan tugas yang dilakukan terhadap db
2. type userRepositoryImpl struct : variabel apa saja yang menempel pada class
3. func NewUserRepository(db *gorm.DB) UserRepository : class definition atau interpretasi stuct
4. func (r *userRepositoryImpl) Save(user model.User) (model.User, error) : Implemen interfaces salah satu fungsi yang dapat dilakukan


# Terhubung dengan :
1. service -> karena asisten dapur tentu membantu koki
2. main -> manajer merekrut asisten dapur



# Flow yang sudah ada dalam project :
1. user_repository.go -> main.go, user_service.go




# Basic Template :
```go
package repository

import (
	"project_wahcah/internal/model" // Sesuaikan nama modul
	"gorm.io/gorm"
)

// UserRepository (Buku Panduan / Interface)
// Mendefinisikan tugas apa yang BISA dilakukan oleh Asisten Dapur
type UserRepository interface {
	Save(user model.User) (model.User, error)
	// (Nanti bisa ditambah)
	// FindByID(id uint) (model.User, error)
	// FindByEmail(email string) (model.User, error)
}

// userRepositoryImpl (Asisten Dapur Sebenarnya / Struct)
type userRepositoryImpl struct {
	db *gorm.DB // Dia punya koneksi ke Kulkas (DB)
}

// NewUserRepository (Perekrut Asisten Dapur / Constructor)
// Ini adalah "pabrik" yang membuat Asisten Dapur baru
func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepositoryImpl{db: db}
}

// Implementasi tugas "Save"
func (r *userRepositoryImpl) Save(user model.User) (model.User, error) {
	// Ini adalah query GORM
	err := r.db.Create(&user).Error
	if err != nil {
		return model.User{}, err // Kembalikan struct kosong jika error
	}
	return user, nil // Kembalikan user baru (dengan ID)
}
```