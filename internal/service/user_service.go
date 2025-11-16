package service

import (
	"project_wahcah/internal/dto/request"
	"project_wahcah/internal/dto/response"
	"project_wahcah/internal/model"
	"project_wahcah/internal/repository"
	"golang.org/x/crypto/bcrypt" // Import library hash
)

// UserService (Buku Resep / Interface)
type UserService interface {
	CreateUser(req request.CreateUserRequest) (response.UserResponse, error)
}

// userServiceImpl (Koki Sebenarnya / Struct)
type userServiceImpl struct {
	userRepo repository.UserRepository // Dia punya "Asisten Dapur"
}

// NewUserService (Perekrut Koki / Constructor)
func NewUserService(userRepo repository.UserRepository) UserService {
	return &userServiceImpl{userRepo: userRepo}
}

// Implementasi "CreateUser"
func (s *userServiceImpl) CreateUser(req request.CreateUserRequest) (response.UserResponse, error) {

	// 1. LOGIKA BISNIS: Hashing Password
	// (Jangan pernah simpan password plain text!)
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return response.UserResponse{}, err
	}

	// 2. Siapkan "Bahan Mentah" untuk disimpan
	newUser := model.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hashedPassword),
	}

	// 3. Suruh Asisten Dapur (Repo) untuk menyimpan
	createdUser, err := s.userRepo.Save(newUser)
	if err != nil {
		return response.UserResponse{}, err
	}

	// 4. Siapkan "Masakan" (Response) untuk Pelayan
	// (Mapping dari Model ke DTO Response)
	response := response.UserResponse{
		ID:    createdUser.ID,
		Name:  createdUser.Name,
		Email: createdUser.Email,
	}

	return response, nil
}