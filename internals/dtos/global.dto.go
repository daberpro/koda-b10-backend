package dtos

type Response struct {
	Message string `json:"message"`
	Error   bool   `json:"error"`
	Data    any    `json:"data"`
}

type CreationHeaderPermisson struct {
	Permisson string `header:"x-permission"`
}
