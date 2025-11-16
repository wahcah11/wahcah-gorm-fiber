# util adalah alat bantu umum direstoran
# util berisi fungsi non utama. contoh koki tugasnya memasak tidak perlu tau proses membuat garam


# Flow atau elemen yang harus ada :
1. func HashPassword(password string) (string, error) : fungsi biasa dengan kembalian

# Terhubung dengan :
1. seluruh peran : karena alat yang sifatnya umum



# Flow yang sudah ada dalam project :
1. password.go -> user_service.go




# Basic Template :
```go
package util

import "golang.org/x/crypto/bcrypt"

// HashPassword adalah "Alat" pembuat hash
func HashPassword(password string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}

// CheckPasswordHash adalah "Alat" pengecek hash
func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil // true jika cocok, false jika tidak
}
```