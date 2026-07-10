package dto

type CreateUserRequest struct {
	Email string `json:"email" binding:"required,email"`
	Role  int    `json:"role" binding:"required"`
}

type CreateUserResponse struct {
	ID      uint64 `json:"id"`
	Message string `json:"message"`
}

type UserResponse struct {
	ID    uint64 `json:"id"`
	Email string `json:"email"`
	Role  string `json:"role"`
}
