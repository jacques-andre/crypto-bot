package models

type Candle struct {
	OpenPrice  float64
	ClosePrice float64
	StartTime  int
}

type RsiValues struct {
	Time int64
	RSI  float64
}
