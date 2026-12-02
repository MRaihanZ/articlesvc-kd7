package models

type Response[D any] struct {
	Code   int     `json:"code"`
	Status string  `json:"status"`
	Error  *string `json:"error"`
	Data   D       `json:"data"`
}
