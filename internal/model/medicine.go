package model

type Medicine struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Batch    string `json:"batch"`
	Quantity int    `json:"quantity"`
}
