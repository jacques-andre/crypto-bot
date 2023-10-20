package internal

import (
	"crypto-bot/bot/models"
	"crypto-bot/bot/pkg/config"
	"errors"
	"fmt"
)

type BackTester struct {
	Candles []models.Candle
	Config  *config.Config
}

func NewBackTester(candles []models.Candle, config *config.Config) *BackTester {
	return &BackTester{
		Candles: candles,
		Config:  config,
	}
}

func (b *BackTester) BackTestRSIStrategy(period int) (map[models.Candle]*models.Trade, error) {
	if len(b.Candles) < 20 {
		return nil, errors.New("data set too small")
	}
	tech := NewTechnical(b.Candles)

	trades := make(map[models.Candle]*models.Trade)
	rsi := tech.CalculateRSI(period)
	inPosition := false
	var currentTrade *models.Trade

	for i := period; i < len(b.Candles); i++ {
		fmt.Printf("i:%d, rsi:%f \n", i, rsi[i])
		candle := b.Candles[i]
		// Buy condition: RSI crosses below oversold threshold
		if rsi[i] < b.Config.LowRSI && !inPosition {
			trade := NewTrade(candle.ClosePrice, candle.Symbol)
			inPosition = true
			currentTrade = trade
		}
		// Sell condition: RSI crosses above overbought threshold
		if rsi[i] > b.Config.HighRSI && inPosition {
			if currentTrade != nil {
				currentTrade.SellPrice = candle.ClosePrice
				inPosition = false
				trades[candle] = currentTrade
			}
		}
	}
	return trades, nil
}
