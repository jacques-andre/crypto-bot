package technical

import "cryptobot/models"

func CalculateRSI(candles []*models.Candle, period int) float64 {
	if len(candles) < period+1 {
		// Not enough data to calculate RSI
		return 0.0
	}

	var gains, losses float64

	// Calculate the daily price changes and separate into gains and losses
	for i := 1; i <= period; i++ {
		priceChange := candles[i].ClosePrice - candles[i-1].ClosePrice
		if priceChange >= 0 {
			gains += priceChange
		} else {
			losses += -priceChange // Take the absolute value for losses
		}
	}

	// Calculate the average gain and average loss
	averageGain := gains / float64(period)
	averageLoss := losses / float64(period)

	if averageLoss == 0 {
		// Avoid division by zero
		return 100.0
	}

	// Calculate the relative strength (RS)
	rs := averageGain / averageLoss

	// Calculate the RSI
	rsi := 100 - (100 / (1 + rs))

	return rsi
}
