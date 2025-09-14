package dto

type (
	SignInDTO struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required,min=8,max=100"`
	}

	SignUpDTO struct {
		FirstName string `json:"first_name" binding:"required"`
		LastName  string `json:"last_name" binding:"required"`
		Email     string `json:"email" binding:"required,email"`
		Password  string `json:"password" binding:"required,min=8,max=20"`
	}

	AuthResponseDTO struct {
		User  UserResponseDTO `json:"user"`
		Token string          `json:"token"`
	}
)
