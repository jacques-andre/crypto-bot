package technical

import (
	"cryptobot/models"
	"fmt"
	"sort"

	"github.com/cinar/indicator"
)

func CalculateRSI(candles []models.Candle, period int) float64 {
	sort.Slice(candles, func(i, j int) bool {
		return candles[j].StartTime > candles[i].StartTime
	})
	closePrices := make([]float64, len(candles))
	fmt.Printf("itterating through candles... \n")
	for i, v := range candles {
		fmt.Printf("%d %+v \n", i, v)
		closePrices = append(closePrices, v.ClosePrice)
	}
	fmt.Printf("close prices: %+v \n", closePrices)
	rs, rsi := indicator.RsiPeriod(period, closePrices)
	fmt.Printf("rs: %+v \n", rs)
	fmt.Printf("rsi: %+v \n", rsi)
	return 1.00
}
