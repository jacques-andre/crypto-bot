package technical

import (
	"cryptobot/models"
	"math"
)

func CalculateRSI(candles []*models.Candle, period int) []models.RsiValues {
	if len(candles) < period {
		return nil
	}

	rsiValues := make([]models.RsiValues, len(candles)-period+1)

	// Calculate average gain and average loss for the initial period
	var avgGain, avgLoss float64
	for i := 1; i <= period; i++ {
		change := candles[i].ClosePrice - candles[i-1].ClosePrice
		if change > 0 {
			avgGain += change
		} else {
			avgLoss += math.Abs(change)
		}
	}
	avgGain /= float64(period)

	// Check if avgLoss is zero to avoid division by zero
	if avgLoss == 0 {
		rsiValues[0] = models.RsiValues{
			Time: candles[period].StartTime,
			RSI:  100,
		}
	} else {
		avgLoss /= float64(period)
	}

	// Calculate RSI values for the rest of the data
	for i := period; i < len(candles); i++ {
		change := candles[i].ClosePrice - candles[i-1].ClosePrice
		if change > 0 {
			avgGain = (avgGain*(float64(period)-1) + change) / float64(period)
			avgLoss = avgLoss * (float64(period) - 1) / float64(period)
		} else {
			avgGain = avgGain * (float64(period) - 1) / float64(period)
			avgLoss = (avgLoss*(float64(period)-1) + math.Abs(change)) / float64(period)
		}

		// Calculate Relative Strength (RS) and RSI
		rs := avgGain / avgLoss
		rsi := 100 - (100 / (1 + rs))

		rsiValues[i-period+1] = models.RsiValues{
			Time: candles[i].StartTime,
			RSI:  rsi,
		}
	}

	return rsiValues
}
