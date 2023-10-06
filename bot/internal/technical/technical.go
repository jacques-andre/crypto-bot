package technical

import (
	"cryptobot/models"
	"fmt"
	"sort"

	"github.com/cinar/indicator"
)

func CalculateRSI(candles []*models.Candle, period int) float64 {
	sort.Slice(candles, func(i, j int) bool {
		return candles[i].StartTime > candles[j].StartTime
	})
	var closePrices []float64
	fmt.Printf("itterating through candles... \n")
	for i, v := range candles {
		fmt.Printf("%d %+v", i, v)
		closePrices = append(closePrices, v.ClosePrice)
	}
	rs, rsi := indicator.Rsi(closePrices)
	fmt.Printf("rs: %+v \n", rs)
	fmt.Printf("rsi: %+v \n", rsi)
	return 1.00
}
