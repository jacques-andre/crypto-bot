package main

import (
	"cryptobot/internal"
	"fmt"
	"net/http"
)

func main() {
	client := http.DefaultClient
	service := internal.NewService(client)
	candles, _ := service.GetCandleData()

	for i, k := range candles {
		fmt.Printf("got this candle (%d) %+v \n", i, k)
	}
}
