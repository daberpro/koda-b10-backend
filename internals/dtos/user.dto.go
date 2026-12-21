package dtos

type UserRequestBody struct {
	Name     string `json:"name" form:"name" binding:"omitempty"`
	Email    string `json:"email" form:"email" binding:"omitempty,email"`
	Password string `json:"password" form:"password"`
}

type UserResponseBody struct {
	Name  string `json:"name" form:"name" binding:"omitempty"`
	Email string `json:"email" form:"email" binding:"omitempty,email"`
}
