package internal

import (
	"cryptobot/models"
	"sort"

	"github.com/cinar/indicator"
)

func CalculateRSI(candles []models.Candle, period int) []float64 {
	sort.Slice(candles, func(i, j int) bool {
		return candles[j].StartTime > candles[i].StartTime
	})
	closePrices := make([]float64, 0)
	for _, v := range candles {
		closePrices = append(closePrices, v.ClosePrice)
	}
	_, rsi := indicator.RsiPeriod(period, closePrices)
	return rsi
}
