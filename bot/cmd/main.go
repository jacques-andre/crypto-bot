package main

import (
	"cryptobot/internal"
	"cryptobot/internal/technical"
	"cryptobot/models"
	"fmt"
	"net/http"
)

func printRSISlice(rsiValues []models.RsiValues) {
	fmt.Println("RSI Values:")
	for _, rsi := range rsiValues {
		fmt.Printf("(%d) rsi: %+v value:%f \n", rsi.Time, rsi, rsi.RSI)
	}
}

func main() {
	client := http.DefaultClient
	service := internal.NewService(client)

	token, err := service.GetToken()
	if err != nil {
		fmt.Printf("unable to get token %s \n", err)
	}
	conn, err := service.CreateWebSocketConnection(fmt.Sprintf("wss://ws-api-spot.kucoin.com?token=%s", token))
	if err != nil {
		fmt.Printf("unable to create socket connection")
	}
	service.WebsocketConn = conn
	service.SubscribeToKucoinStream("/market/candles:BTC-USDT_3min")
	candleChannel := make(chan models.Candle)

	go service.HandleWebSocketMessages(candleChannel)

	var candles []*models.Candle
	var currentCandle *models.Candle

	for v := range candleChannel {
		if currentCandle != nil && v.StartTime != currentCandle.StartTime {
			candles = append(candles, currentCandle)
		}
		currentCandle = &v

		fmt.Printf("sending ping... \n")
		service.PingStream()
		if len(candles) == 3 {
			fmt.Printf("calculating rsi...\t")
			rsiCalculations := technical.CalculateRSI(candles, 14)
			printRSISlice(rsiCalculations)
			fmt.Print("done \n")
			candles = nil
		}
		fmt.Printf("v:%+v \n", v)
	}
}
