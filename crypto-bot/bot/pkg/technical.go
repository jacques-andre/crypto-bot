package internal

import (
	"crypto-bot/bot/models"
	"sort"

	"github.com/cinar/indicator"
)

type Techinical struct {
	Candles []*models.Candle
}

func NewTechnical(candles []*models.Candle) *Techinical {
	sort.Slice(candles, func(i, j int) bool {
		return candles[j].StartTime > candles[i].StartTime
	})
	return &Techinical{
		Candles: candles,
	}
}

func (t *Techinical) CalculateRSI(period int) []float64 {
	closePrices := make([]float64, 0)
	for _, v := range t.Candles {
		closePrices = append(closePrices, v.ClosePrice)
	}
	_, rsi := indicator.RsiPeriod(period, closePrices)
	return rsi
}

func (t *Techinical) IchimokuCloud() ([]float64, []float64, []float64, []float64, []float64) {
	closePrices := make([]float64, 0)
	highPrices := make([]float64, 0)
	lowPrices := make([]float64, 0)
	for _, v := range t.Candles {
		closePrices = append(closePrices, v.ClosePrice)
		highPrices = append(highPrices, v.HighPrice)
		lowPrices = append(lowPrices, v.LowPrice)
	}
	return indicator.IchimokuCloud(highPrices, lowPrices, closePrices)
}
