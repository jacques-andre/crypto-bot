package models

type Candle struct {
	OpenPrice  float64 `json:"open_price"`
	ClosePrice float64 `json:"close_price"`
	HighPrice  float64 `json:"high_price"`
	LowPrice   float64 `json:"low_price"`
	Volume     float64 `json:"volume"`
	StartTime  int     `json:"start_time"`
	Symbol     string  `json:"symbol"`
	TimeRange  string  `json:"time_range"`
}

type Trade struct {
	TradeID   string
	BuyPrice  float64
	SellPrice float64
	Symbol    string
	Type      string
}
