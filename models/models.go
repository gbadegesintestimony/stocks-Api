package models

type Stock struct {
	StockID int64   `gorm:"primaryKey" json:"id"`
	Name    string  `json:"name"`
	Price   float64 `json:"price"`
	Company string  `json:"company"`
}
