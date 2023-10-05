package main

import (
	"cryptobot/internal"
	"cryptobot/internal/technical"
	"cryptobot/models"
	"fmt"
	"net/http"
	"time"
)

func printRSISlice(rsiValues []*models.RsiValues) {
	fmt.Println("RSI Values:")
	for _, rsi := range rsiValues {
		timeObj := time.Unix(rsi.Time, 0)
		prettyTimeString := timeObj.Format("Monday, January 02, 2006 15:04:05 MST")
		fmt.Printf("(%s) rsi: %+v \n", prettyTimeString, rsi)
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
	service.SubscribeToKucoinStream("/market/candles:BTC-USDT_5min")
	candleChannel := make(chan models.Candle)

	go service.HandleWebSocketMessages(candleChannel)

	var candles []*models.Candle
	for v := range candleChannel {
		candles = append(candles, &v)
		if len(candles) == 100 {
			fmt.Printf("calculating rsi...\t")
			printRSISlice(technical.CalculateRSI(candles, 14))
			fmt.Print("done \n")
			candles = nil
		}
		fmt.Printf("v:%+v \n", v)
	}
}
