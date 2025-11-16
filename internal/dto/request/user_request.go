package request

// CreateUserRequest adalah DTO untuk input
type CreateUserRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}