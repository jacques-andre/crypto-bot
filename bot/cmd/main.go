package main

import (
	"cryptobot/internal"
	"cryptobot/internal/technical"
	"cryptobot/models"
	"fmt"
	"net/http"
	"time"
)

func old() {
	client := http.DefaultClient
	service := internal.NewService(client)
	candles, _ := service.GetCandleData()

	for i, k := range candles {
		fmt.Printf("got this candle (%d) %+v \n", i, k)
	}

	period := 14
	rsiValues := technical.CalculateRSI(candles, period)

	fmt.Println("RSI Values:")
	for i, rsi := range rsiValues {
		fmt.Printf("Time: %s, RSI: %.2f\n", time.Unix(rsi.Time, 0).Format("2006-01-02 15:04:05"), rsi.RSI)
		if i == 5 {
			break
		}
	}
}

func main() {
	client := http.DefaultClient
	service := internal.NewService(client)

	// Create a WebSocket connection to KuCoin
	conn, err := service.CreateWebSocketConnection("wss://ws-api-spot.kucoin.com?token=2neAiuYvAU61ZDXANAGAsiL4-iAExhsBXZxftpOeh_55i3Ysy2q2LEsEWU64mdzUOPusi34M_wGoSf7iNyEWJ-xLehpvHKZlcd7LtepFFNj32lNwHT55FdiYB9J6i9GjsxUuhPw3BlrzazF6ghq4LzQIp2uteSfGPZnsA1hvpFo=.TWuMBtCk5KVhfwEwX52tWw==")
	if err != nil {
		fmt.Printf("unable to create socket connection")
	}
	service.WebsocketConn = conn
	service.SubscribeToKucoinStream("/market/candles:BTC-USDT_1min")
	candleChannel := make(chan models.Candle)

	go service.HandleWebSocketMessages(candleChannel)
	for v := range candleChannel {
		fmt.Printf("v:%+v \n", v)
	}
}
