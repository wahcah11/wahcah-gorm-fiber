# DTO Terdiri dari Input (Resep) dan Output (Masakan)
# Input adalah request
# Output adalah response

# Flow atau elemen yang harus ada :
1. Struct : mendefinisikan secara oop yang menempel pada kelas (nama file)


# Terhubung dengan :
1. service -> karena service adalah koki maka bisa mengatur resep dan hasil makanan
2. controller -> input digunakan sebagai validasi pada data yang diterima controller



# Flow yang sudah ada dalam project :
1. user_request.go -> user_service.go, user_controller.go
1. user_response.go -> user_service.go




# Basic Template :
```go
package request

// CreateUserRequest adalah DTO untuk input
type CreateUserRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}
```

```go
package response

// UserResponse adalah DTO untuk output
type UserResponse struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}
```