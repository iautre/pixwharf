package dto

type RegisterParams struct {
	Phone string `json:"phone"`
	// Email       string `json:"email"`
	Name        string `json:"name"`
	Description string `json:"description"`
}
type LoginParams struct {
	Accout string `json:"accout"`
	Code   string `json:"code"`
}

type LoginRes struct {
	Token    string `json:"token"`
	UserId   string `json:"userId"`
	Nickname string `json:"nickname"`
}
