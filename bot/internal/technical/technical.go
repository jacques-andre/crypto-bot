package technical

import "cryptobot/models"

func CalculateRSI(candles []*models.Candle, period int) []*models.RsiValues {
	if len(candles) <= period {
		return nil
	}

	var gains []float64
	var losses []float64
	var rsiValues []*models.RsiValues

	for i := 1; i < len(candles); i++ {
		priceDiff := candles[i].ClosePrice - candles[i-1].ClosePrice
		if priceDiff > 0 {
			gains = append(gains, priceDiff)
			losses = append(losses, 0)
		} else {
			gains = append(gains, 0)
			losses = append(losses, -priceDiff)
		}

		if i >= period {
			avgGain := SimpleMovingAverage(gains[i-period : i])
			avgLoss := SimpleMovingAverage(losses[i-period : i])
			rs := avgGain / avgLoss
			rsi := 100 - (100 / (1 + rs))
			rsiValues = append(rsiValues, &models.RsiValues{
				Time: int64(candles[i].StartTime),
				RSI:  rsi,
			})
		}
	}

	return rsiValues
}

func SimpleMovingAverage(data []float64) float64 {
	sum := 0.0
	for _, value := range data {
		sum += value
	}
	return sum / float64(len(data))
}
