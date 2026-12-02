package models

type Response[D any] struct {
	Code    int     `json:"code"`
	Message string  `json:"message"`
	Error   *string `json:"error"`
	Data    D       `json:"data"`
}
