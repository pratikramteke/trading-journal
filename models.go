package main

type User struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type Trade struct {
	ID        int     `json:"id"`
	UserId    int     `json:"userId"`
	Symbol    string  `json:"symbol"`
	Type      string  `json:"type"`
	EntryPrice  float64 `json:"entryPrice"`
	ExitPrice float64 `json:"exitPrice"`
	Quantity  float64 `json:"quantity"`
	Pnl    float64 `json:"pnl"`
}
