package view

type Address struct {
	Country string `json:"country" example:"Россия"`
	City    string `json:"city"    example:"Москва"`
	Street  string `json:"street"  example:"ул. Ленина, 1"`
}
