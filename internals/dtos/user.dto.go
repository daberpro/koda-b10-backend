package dtos

type UserRequestBody struct {
	Name     string `json:"name" form:"name"`
	Email    string `json:"email" form:"email"`
	Password string `json:"password" form:"password"`
}

type UserResponseBody struct {
	Name  string `json:"name" form:"name"`
	Email string `json:"email" form:"email"`
}
