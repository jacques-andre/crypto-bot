package models

type Candle struct {
	OpenPrice  float64
	ClosePrice float64
	HighPrice  float64
	LowPrice   float64
	Volume     float64
	StartTime  int
	Symbol     string
	TimeRange  string
}

type Trade struct {
	TradeID   string
	BuyPrice  float64
	SellPrice float64
	Symbol    string
	Type      string
}
